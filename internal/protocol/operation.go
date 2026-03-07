package protocol

import "encoding/json"

const (
	OpInsert = "insert"
	OpDelete = "delete"
	OpCursor = "cursor"
)

type Operation struct {
	Type     string `json:"type"`
	Char     string `json:"char"`
	Position int    `json:"position"`
	UserID   string `json:"user_id"`
	Version  int    `json:"version"`
}

type Message struct {
	Event string          `json:"event"`
	E     bool            `json:"e"`
	Data  json.RawMessage `json:"data"`
}
