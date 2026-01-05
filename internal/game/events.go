package game

type EventProducer interface {
	SendGameStart(gameID, p1, p2 string)
	SendMove(gameID, playerID string, col int)
	SendGameEnd(gameID, winnerID string, reason string)
}
