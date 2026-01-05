package repository

import (
	"log"
	"sync"
)

type MemoryRepo struct {
	results []map[string]string
	mu      sync.Mutex
}

func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{
		results: make([]map[string]string, 0),
	}
}

func (r *MemoryRepo) SaveGameResult(gameID, p1, p2, winnerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.results = append(r.results, map[string]string{
		"game_id":   gameID,
		"player1":   p1,
		"player2":   p2,
		"winner_id": winnerID,
	})
	log.Printf("[MemoryRepo] Saved Game: %s (Winner: %s)", gameID, winnerID)
	return nil
}
