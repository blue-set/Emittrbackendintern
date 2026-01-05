package handlers

import (
	"log"
	"net/http"

	"4row-game/internal/game"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for now (development)
	},
}

type WSHandler struct {
	Manager *game.Manager
}

func NewWSHandler(m *game.Manager) *WSHandler {
	return &WSHandler{Manager: m}
}

func (h *WSHandler) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	// Identify player
	// Ideally, we get a token from query params or headers.
	// For now, we'll generate a UUID if not provided, or expect it in query param "userId".
	playerID := r.URL.Query().Get("userId")
	if playerID == "" {
		playerID = uuid.New().String()
	}

	player := game.NewPlayer(playerID, conn)
	
	// Register to Manager (Connect)
	h.Manager.Register <- player

	// Start threads
	go player.WritePump()
	go player.ReadPump()
	
	log.Printf("Player %s connected", playerID)
}
