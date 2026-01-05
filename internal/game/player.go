package game

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer.
	maxMessageSize = 512
)

type PlayerType int

const (
	PlayerHuman PlayerType = iota
	PlayerBot
)

type Player struct {
	ID             string
	Type           PlayerType
	Conn           *websocket.Conn
	Send           chan []byte
	mu             sync.RWMutex
	Active         bool
	DisconnectTime time.Time
	
	// The game this player is currently in (if any)
	CurrentGame *Game
}

func NewPlayer(id string, conn *websocket.Conn) *Player {
	return &Player{
		ID:     id,
		Type:   PlayerHuman,
		Conn:   conn,
		Send:   make(chan []byte, 256), // Buffered channel
		Active: true,
	}
}

func NewBot() *Player {
	return &Player{
		ID:     "bot-ai",
		Type:   PlayerBot,
		Active: true,
	}
}

// ReadPump pumps messages from the websocket connection to the hub.
// The application runs ReadPump in a per-connection goroutine.
func (p *Player) ReadPump() {
	defer func() {
		p.handleDisconnect()
	}()
	
	if p.Type == PlayerBot {
		return
	}

	p.Conn.SetReadLimit(maxMessageSize)
	p.Conn.SetReadDeadline(time.Now().Add(pongWait))
	p.Conn.SetPongHandler(func(string) error { p.Conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })

	for {
		_, message, err := p.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}
		
		// Handle incoming messages
		// For now, we assume simple JSON handling handled by Game or Manager,
		// but typically we'd parse here or send raw bytes to a central handler.
		// Detailed handling will be added in Game.HandleMove
		if p.CurrentGame != nil {
			p.CurrentGame.HandleInput(p, message)
		}
	}
}

// WritePump pumps messages from the hub to the websocket connection.
// A goroutine running WritePump is started for each connection.
func (p *Player) WritePump() {
	if p.Type == PlayerBot {
		return
	}
	
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		p.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-p.Send:
			p.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// The hub closed the channel.
				p.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := p.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued chat messages to the current websocket message.
			n := len(p.Send)
			for i := 0; i < n; i++ {
				w.Write(<-p.Send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			p.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := p.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (p *Player) SendMessage(msg interface{}) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if !p.Active {
		return
	}
	
	if p.Type == PlayerBot {
		return
	}
	
	// Convert to JSON
	bytes, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}

	select {
	case p.Send <- bytes:
	default:
		// Channel full, might need to close connection but for now just log
		log.Println("Player send channel full")
	}
}

func (p *Player) handleDisconnect() {
	p.mu.Lock()
	p.Active = false
	p.DisconnectTime = time.Now()
	p.mu.Unlock()
	
	if p.CurrentGame != nil {
		p.CurrentGame.HandleDisconnect(p)
	}
	if p.Conn != nil {
		p.Conn.Close()
	}
}
