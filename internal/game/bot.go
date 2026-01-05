package game

import (
	"math/rand"
	"time"
)

// GetBotMove returns the best column for the bot to play
func (g *Game) GetBotMove(botVal int) int {
	// botVal is 1 or 2. Opponent is 3 - botVal.
	opponentVal := 3 - botVal
	
	// 1. Check for immediate win
	if col := g.findWinningMove(botVal); col != -1 {
		return col
	}

	// 2. Block opponent's immediate win
	if col := g.findWinningMove(opponentVal); col != -1 {
		return col
	}

	// 3. Prefer center column if available
	if g.isValidMove(3) {
		return 3
	}
	
	// 4. Random valid move
	// Get all valid moves
	var validMoves []int
	for c := 0; c < Cols; c++ {
		if g.isValidMove(c) {
			validMoves = append(validMoves, c)
		}
	}
	
	if len(validMoves) == 0 {
		return -1 // Should not happen if game is not over
	}
	
	rand.Seed(time.Now().UnixNano())
	return validMoves[rand.Intn(len(validMoves))]
}

func (g *Game) findWinningMove(playerVal int) int {
	// Simulate placing a piece in each column
	for c := 0; c < Cols; c++ {
		if !g.isValidMove(c) {
			continue
		}
		
		// Find row
		r := g.getDropRow(c)
		
		// Temporarily place
		g.Board[r][c] = playerVal
		
		// Check win
		won := g.checkWin() == playerVal
		
		// Revert
		g.Board[r][c] = 0
		
		if won {
			return c
		}
	}
	return -1
}

func (g *Game) isValidMove(col int) bool {
	return g.Board[0][col] == 0
}

func (g *Game) getDropRow(col int) int {
	for r := Rows - 1; r >= 0; r-- {
		if g.Board[r][col] == 0 {
			return r
		}
	}
	return -1
}
