package repository

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

type PostgresRepo struct {
	DB *sql.DB
}

func NewPostgresRepo(connStr string) (*PostgresRepo, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}
	
	// Create table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS game_results (
			id SERIAL PRIMARY KEY,
			game_id UUID NOT NULL,
			player1_id VARCHAR(50) NOT NULL,
			player2_id VARCHAR(50) NOT NULL,
			winner_id VARCHAR(50),
			ended_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		log.Printf("Failed to create table: %v", err)
	}

	return &PostgresRepo{DB: db}, nil
}

func (r *PostgresRepo) SaveGameResult(gameID, p1, p2, winnerID string) error {
	query := `INSERT INTO game_results (game_id, player1_id, player2_id, winner_id) VALUES ($1, $2, $3, $4)`
	_, err := r.DB.Exec(query, gameID, p1, p2, winnerID)
	return err
}
