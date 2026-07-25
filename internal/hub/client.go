package hub

import (
	"context"
	"github.com/coder/websocket"
	"time"
)

type Client struct {
	conn *websocket.Conn
	send chan []byte
}

func NewClient(conn *websocket.Conn) *Client {
	return &Client{
		conn: conn,
		send: make(chan []byte, 16),
	}
}

func (c *Client) WritePump() {
	for msg := range c.send {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		c.conn.Write(ctx, websocket.MessageText, msg)
		cancel()
	}
}

func (c *Client) ReadPump(h *Hub) {
	defer func() {
		h.Unregister(c)
		c.conn.CloseNow()
	}()

	for {
		_, msg, err := c.conn.Read(context.Background())
		if err != nil {
			return
		}
		h.Broadcast(msg)
	}
}
