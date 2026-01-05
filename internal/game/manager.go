package game

import (
	"log"
	"sync"
	"time"
)

type QueuedPlayer struct {
	Player   *Player
	JoinedAt time.Time
}

type Repository interface {
	SaveGameResult(gameID, p1, p2, winnerID string) error
}

type Manager struct {
	// Matchmaking
	waitingQueue []*QueuedPlayer
	queueMu      sync.Mutex

	// Active Games
	games   map[string]*Game
	gamesMu sync.RWMutex

	// Player Registry (PlayerID -> GameID)
	activeSessions map[string]string
	sessionsMu     sync.RWMutex

	// Channels
	Register   chan *Player
	Unregister chan *Player
	
	// Dependencies
	EventProducer EventProducer
	Repo          Repository
}

func NewManager(ep EventProducer, repo Repository) *Manager {
	return &Manager{
		waitingQueue:   make([]*QueuedPlayer, 0),
		games:          make(map[string]*Game),
		activeSessions: make(map[string]string),
		Register:       make(chan *Player),
		Unregister:     make(chan *Player),
		EventProducer:  ep,
		Repo:           repo,
	}
}

func (m *Manager) Run() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case player := <-m.Register:
			m.handleJoin(player)
		case player := <-m.Unregister:
			// Unregister is typically for total disconnection cleanup
			// But for now, we rely on Reconnection logic in Game
			_ = player
		case <-ticker.C:
			m.checkQueueTimeouts()
		}
	}
}

func (m *Manager) handleJoin(player *Player) {
	// 1. Check if player has an active session (Reconnection)
	m.sessionsMu.Lock()
	gameID, exists := m.activeSessions[player.ID]
	m.sessionsMu.Unlock()

	if exists {
		m.gamesMu.RLock()
		game, gameExists := m.games[gameID]
		m.gamesMu.RUnlock()

		if gameExists {
			log.Printf("Player %s reconnecting to game %s", player.ID, gameID)
			game.Reconnect(player)
			return
		} else {
			// Game might have finished or expired
			m.sessionsMu.Lock()
			delete(m.activeSessions, player.ID)
			m.sessionsMu.Unlock()
		}
	}

	// 2. Add to Queue
	m.queueMu.Lock()
	m.waitingQueue = append(m.waitingQueue, &QueuedPlayer{
		Player:   player,
		JoinedAt: time.Now(),
	})
	log.Printf("Player %s queued. Queue size: %d", player.ID, len(m.waitingQueue))
	
	// Check if we can match immediately
	if len(m.waitingQueue) >= 2 {
		p1Wrapper := m.waitingQueue[0]
		p2Wrapper := m.waitingQueue[1]
		m.waitingQueue = m.waitingQueue[2:]
		m.queueMu.Unlock()
		
		m.createGame(p1Wrapper.Player, p2Wrapper.Player)
	} else {
		m.queueMu.Unlock()
	}
}

func (m *Manager) checkQueueTimeouts() {
	m.queueMu.Lock()
	defer m.queueMu.Unlock()
	
	now := time.Now()
	// Filter out players who need to play against bot
	var remaining []*QueuedPlayer
	
	for _, qp := range m.waitingQueue {
		if now.Sub(qp.JoinedAt) >= 10*time.Second {
			// Trigger Bot Game
			log.Printf("Player %s waited >10s. Creating Bot Game.", qp.Player.ID)
			go m.createGame(qp.Player, NewBot())
		} else {
			remaining = append(remaining, qp)
		}
	}
	
	m.waitingQueue = remaining
}

func (m *Manager) createGame(p1, p2 *Player) {
	// Create Game Instance
	game := NewGame(p1, p2, m) // We'll implement NewGame
	
	// Register Sessions
	m.sessionsMu.Lock()
	if p1.Type == PlayerHuman {
		m.activeSessions[p1.ID] = game.ID
	}
	if p2.Type == PlayerHuman {
		m.activeSessions[p2.ID] = game.ID
	}
	m.sessionsMu.Unlock()

	// Add to Games Map
	m.gamesMu.Lock()
	m.games[game.ID] = game
	m.gamesMu.Unlock()

	// Start Game
	log.Printf("Game %s started between %s and %s", game.ID, p1.ID, p2.ID)
	go game.Run()
}

// Called by Game when it ends
func (m *Manager) EndGame(gameID string, winnerID string) {
	m.gamesMu.Lock()
	game, exists := m.games[gameID]
	delete(m.games, gameID)
	m.gamesMu.Unlock()

	if !exists {
		return
	}
	
	// Save Result
	if m.Repo != nil {
		p1ID := game.Players[0].ID
		p2ID := game.Players[1].ID
		go func() {
			if err := m.Repo.SaveGameResult(gameID, p1ID, p2ID, winnerID); err != nil {
				log.Printf("Failed to save game result: %v", err)
			}
		}()
	}

	// Clean up sessions
	m.sessionsMu.Lock()
	for _, p := range game.Players {
		if p != nil && p.Type == PlayerHuman {
			delete(m.activeSessions, p.ID)
		}
	}
	m.sessionsMu.Unlock()
	
	log.Printf("Game %s ended and cleaned up", gameID)
}
