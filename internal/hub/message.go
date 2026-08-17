package hub

import (
	"encoding/json"
	"time"
)

type Op int

const (
	Unknown Op = iota
	Auth
	Message
)

type Envelope struct {
	Op      Op              `json:"op"`
	Payload json.RawMessage `json:"payload"`
}

type AuthPayload struct {
	Token string `json:"token"`
}

type IncomingMessage struct {
	Content string `json:"content"`
}

type OutgoingMessage struct {
	Id        int64     `json:"id"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
	AuthorID  string    `json:"author_id"`
}
