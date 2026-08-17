package hub

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Hub struct {
	pool       *pgxpool.Pool
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan OutgoingMessage
}

func New(pool *pgxpool.Pool) *Hub {
	return &Hub{
		pool:       pool,
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan OutgoingMessage),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.clients[c] = true

		case c := <-h.unregister:
			delete(h.clients, c)
			close(c.send)

		case out := <-h.broadcast:
			for c := range h.clients {
				c.send <- out
			}
		}
	}
}

func (h *Hub) Register(c *Client) {
	h.register <- c
}

func (h *Hub) Unregister(c *Client) {
	h.unregister <- c
}

func (h *Hub) Broadcast(out OutgoingMessage) {
	h.broadcast <- out
}

func (h *Hub) SaveMessage(in IncomingMessage, authorID string) (OutgoingMessage, error) {
	var out OutgoingMessage
	out.Content = in.Content
	out.AuthorID = authorID

	err := h.pool.QueryRow(context.Background(),
		`INSERT INTO chatapp.messages (content, author_id)
		VALUES ($1, $2)
		RETURNING id, created_at`,
		in.Content, authorID,
	).Scan(&out.Id, &out.Timestamp)

	return out, err
}
