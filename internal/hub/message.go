package hub

import "time"

type IncomingMessage struct {
	Content string `json:"content"`
}

type OutgoingMessage struct {
	Id        int64     `json:"id"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}
