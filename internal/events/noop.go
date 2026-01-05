package events

import "log"

type ConsoleProducer struct{}

func NewConsoleProducer() *ConsoleProducer {
	return &ConsoleProducer{}
}

func (c *ConsoleProducer) SendGameStart(gameID, p1, p2 string) {
	log.Printf("[EVENT] GameStart: %s (P1: %s, P2: %s)", gameID, p1, p2)
}

func (c *ConsoleProducer) SendMove(gameID, playerID string, col int) {
	log.Printf("[EVENT] Move: Game %s, Player %s, Col %d", gameID, playerID, col)
}

func (c *ConsoleProducer) SendGameEnd(gameID, winnerID string, reason string) {
	log.Printf("[EVENT] GameEnd: %s, Winner %s, Reason: %s", gameID, winnerID, reason)
}
