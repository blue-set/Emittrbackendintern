package game

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Game struct {
	ID        string
	Board     [Rows][Cols]int
	Players   [2]*Player // 0: P1, 1: P2
	Turn      int        // 0 or 1
	Status    GameStatus
	mu        sync.RWMutex
	
	Manager   *Manager
	
	// Reconnection
	reconnectTimer *time.Timer
	reconnectMu    sync.Mutex
}

func NewGame(p1, p2 *Player, manager *Manager) *Game {
	id := uuid.New().String()
	g := &Game{
		ID:      id,
		Players: [2]*Player{p1, p2},
		Turn:    0, // P1 starts
		Status:  StatusPlaying,
		Manager: manager,
	}
	
	// Link players to game
	p1.CurrentGame = g
	p2.CurrentGame = g
	
	// Notify Game Start
	g.broadcast(GameMessage{
		Type: MsgGameStart,
		Payload: map[string]string{
			"gameId": id,
			"p1":     p1.ID,
			"p2":     p2.ID,
		},
	})
	
	if manager.EventProducer != nil {
		manager.EventProducer.SendGameStart(id, p1.ID, p2.ID)
	}
	
	return g
}

func (g *Game) Run() {
	// If bot is P1 (unlikely with current queue logic but possible), it moves first
	if g.Players[g.Turn].Type == PlayerBot {
		go g.botMove()
	}
}

func (g *Game) HandleInput(p *Player, msg []byte) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.Status != StatusPlaying {
		return
	}

	// Identify player index
	pIndex := -1
	if g.Players[0].ID == p.ID {
		pIndex = 0
	} else if g.Players[1].ID == p.ID {
		pIndex = 1
	}

	if pIndex == -1 || pIndex != g.Turn {
		// Not your turn or not in game
		return
	}

	// Parse Move
	var payload MovePayload
	if err := json.Unmarshal(msg, &payload); err != nil {
		return
	}

	// Validate Move
	if payload.Col < 0 || payload.Col >= Cols {
		return
	}

	// Apply Move
	if success := g.applyMove(payload.Col, pIndex+1); success {
		// Emit Event
		if g.Manager.EventProducer != nil {
			g.Manager.EventProducer.SendMove(g.ID, p.ID, payload.Col)
		}
	
		// Check Win
		if winner := g.checkWin(); winner != 0 {
			g.Status = StatusFinished
			g.broadcastState(winner)
			
			winnerID := ""
			if winner == 1 { winnerID = g.Players[0].ID } else { winnerID = g.Players[1].ID }
			
			if g.Manager.EventProducer != nil {
				g.Manager.EventProducer.SendGameEnd(g.ID, winnerID, "win")
			}
			g.Manager.EndGame(g.ID, winnerID)
			return
		}
		
		// Switch Turn
		g.Turn = 1 - g.Turn
		g.broadcastState(0)
		
		// Bot Move Trigger
		if g.Players[g.Turn].Type == PlayerBot && g.Status == StatusPlaying {
			go g.botMove()
		}
	}
}

func (g *Game) botMove() {
	// Simulate thinking time
	time.Sleep(500 * time.Millisecond)
	
	g.mu.Lock()
	defer g.mu.Unlock()
	
	if g.Status != StatusPlaying || g.Players[g.Turn].Type != PlayerBot {
		return
	}
	
	// Calculate best move (Call bot logic)
	// For now, random valid move as placeholder until Bot implemented
	col := g.GetBotMove(g.Turn + 1)
	
	if g.applyMove(col, g.Turn+1) {
		// Emit Event
		if g.Manager.EventProducer != nil {
			g.Manager.EventProducer.SendMove(g.ID, g.Players[g.Turn].ID, col)
		}
		
		if winner := g.checkWin(); winner != 0 {
			g.Status = StatusFinished
			g.broadcastState(winner)
			
			winnerID := ""
			if winner == 1 { winnerID = g.Players[0].ID } else { winnerID = g.Players[1].ID }
			
			if g.Manager.EventProducer != nil {
				g.Manager.EventProducer.SendGameEnd(g.ID, winnerID, "win")
			}
			g.Manager.EndGame(g.ID, winnerID)
			return
		}
		g.Turn = 1 - g.Turn
		g.broadcastState(0)
	}
}

func (g *Game) applyMove(col int, playerVal int) bool {
	// Find first empty row in col
	for r := Rows - 1; r >= 0; r-- {
		if g.Board[r][col] == 0 {
			g.Board[r][col] = playerVal
			return true
		}
	}
	return false
}

func (g *Game) broadcastState(winner int) {
	// construct payload for each player to know who they are
	for i, p := range g.Players {
		payload := StatePayload{
			GameID: g.ID,
			Board:  g.Board,
			Turn:   g.Turn + 1, // 1 or 2
			Status: g.Status,
			YouAre: i + 1,
			Winner: winner,
		}
		p.SendMessage(GameMessage{
			Type:    MsgState,
			Payload: payload,
		})
	}
}

func (g *Game) broadcast(msg GameMessage) {
	for _, p := range g.Players {
		p.SendMessage(msg)
	}
}

// Reconnection Handling
func (g *Game) HandleDisconnect(p *Player) {
	g.reconnectMu.Lock()
	defer g.reconnectMu.Unlock()
	
	if g.Status == StatusFinished {
		return
	}
	
	log.Printf("Player %s disconnected from game %s. Starting 30s timer.", p.ID, g.ID)
	
	// Identify opponent to notify?
	// For now just start timer.
	
	// Create/Reset timer
	if g.reconnectTimer != nil {
		g.reconnectTimer.Stop()
	}
	
	g.reconnectTimer = time.AfterFunc(30*time.Second, func() {
		g.handleForfeit(p)
	})
}

func (g *Game) Reconnect(p *Player) {
	g.reconnectMu.Lock()
	defer g.reconnectMu.Unlock()
	
	if g.reconnectTimer != nil {
		g.reconnectTimer.Stop()
		g.reconnectTimer = nil
	}
	
	// Update player object in Game
	g.mu.Lock()
	if g.Players[0].ID == p.ID {
		g.Players[0] = p
	} else if g.Players[1].ID == p.ID {
		g.Players[1] = p
	}
	p.CurrentGame = g
	p.Active = true // Should be set by ReadPump but ensures safety
	g.mu.Unlock()
	
	log.Printf("Player %s reconnected to game %s.", p.ID, g.ID)
	
	// Send current state
	payload := StatePayload{
		GameID: g.ID,
		Board:  g.Board, // We should copy this if writing concurrently but reading is OK with RLock usually
		Turn:   g.Turn + 1,
		Status: g.Status,
		YouAre: 0, // Need to find out
		Winner: 0,
	}
	
	if g.Players[0].ID == p.ID {
		payload.YouAre = 1
	} else {
		payload.YouAre = 2
	}
	
	p.SendMessage(GameMessage{
		Type:    MsgState,
		Payload: payload,
	})
}

func (g *Game) handleForfeit(disconnectedPlayer *Player) {
	g.mu.Lock()
	defer g.mu.Unlock()
	
	if g.Status != StatusPlaying {
		return
	}
	
	g.Status = StatusForfeit
	winner := 0
	if g.Players[0].ID == disconnectedPlayer.ID {
		winner = 2
	} else {
		winner = 1
	}
	
	log.Printf("Game %s forfeited by %s", g.ID, disconnectedPlayer.ID)
	g.broadcastState(winner)
	
	winnerID := ""
	if winner == 1 { winnerID = g.Players[0].ID } else { winnerID = g.Players[1].ID }
	
	if g.Manager.EventProducer != nil {
		g.Manager.EventProducer.SendGameEnd(g.ID, winnerID, "forfeit")
	}
	
	g.Manager.EndGame(g.ID, winnerID)
}

func (g *Game) checkWin() int {
	// Horizontal, Vertical, Diagonal check
	b := g.Board
	
	// Constants
	rows := Rows
	cols := Cols

	// Helper to check 4 cells
	check := func(r, c, dr, dc int) int {
		val := b[r][c]
		if val == 0 {
			return 0
		}
		for i := 1; i < 4; i++ {
			if r+dr*i < 0 || r+dr*i >= rows || c+dc*i < 0 || c+dc*i >= cols || b[r+dr*i][c+dc*i] != val {
				return 0
			}
		}
		return val
	}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			// Horizontal
			if c <= cols-4 {
				if w := check(r, c, 0, 1); w != 0 { return w }
			}
			// Vertical
			if r <= rows-4 {
				if w := check(r, c, 1, 0); w != 0 { return w }
			}
			// Diagonal Down-Right
			if r <= rows-4 && c <= cols-4 {
				if w := check(r, c, 1, 1); w != 0 { return w }
			}
			// Diagonal Down-Left
			if r <= rows-4 && c >= 3 {
				if w := check(r, c, 1, -1); w != 0 { return w }
			}
		}
	}
	return 0
}
