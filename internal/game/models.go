package game

// Game constants
const (
	Rows = 6
	Cols = 7
)

// CellType represents the state of a single cell on the board
type CellType int

const (
	CellEmpty CellType = 0
	CellP1    CellType = 1
	CellP2    CellType = 2
)

// GameStatus represents the current state of the game
type GameStatus int

const (
	StatusWaiting  GameStatus = 0
	StatusPlaying  GameStatus = 1
	StatusFinished GameStatus = 2
	StatusForfeit  GameStatus = 3
)

// MessageType defines the type of WebSocket messages
type MessageType string

const (
	MsgJoin       MessageType = "join"
	MsgGameStart  MessageType = "game_start"
	MsgMove       MessageType = "move"
	MsgState      MessageType = "state_update"
	MsgGameEnd    MessageType = "game_end"
	MsgError      MessageType = "error"
	MsgPing       MessageType = "ping"
)

// GameMessage is a generic struct for WS communication
type GameMessage struct {
	Type    MessageType `json:"type"`
	Payload interface{} `json:"payload,omitempty"`
}

// MovePayload represents a move action
type MovePayload struct {
	Col int `json:"col"`
}

// StatePayload represents the full game state
type StatePayload struct {
	GameID  string     `json:"gameId"`
	Board   [Rows][Cols]int `json:"board"`
	Turn    int        `json:"turn"` // 1 or 2
	Status  GameStatus `json:"status"`
	YouAre  int        `json:"youAre"` // 1 or 2
	Winner  int        `json:"winner,omitempty"`
}
