package hub

import (
	"context"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type Client struct {
	conn *websocket.Conn
	send chan OutgoingMessage
}

func NewClient(conn *websocket.Conn) *Client {
	return &Client{
		conn: conn,
		send: make(chan OutgoingMessage, 16),
	}
}

func (c *Client) WritePump() {
	for out := range c.send {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := wsjson.Write(ctx, c.conn, out)
		cancel()
		if err != nil {
			return
		}
	}
}

func (c *Client) ReadPump(h *Hub) {
	defer func() {
		h.Unregister(c)
		c.conn.CloseNow()
	}()

	for {
		var in IncomingMessage
		err := wsjson.Read(context.Background(), c.conn, &in)
		if err != nil {
			return
		}

		out := OutgoingMessage{
			Content:   in.Content,
			Timestamp: time.Now(),
		}

		h.Broadcast(out)
	}
}
