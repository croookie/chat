package hub

import (
	"context"
	"fmt"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type Client struct {
	userID string
	conn   *websocket.Conn
	send   chan OutgoingMessage
}

func NewClient(userID string, conn *websocket.Conn) *Client {
	return &Client{
		userID: userID,
		conn:   conn,
		send:   make(chan OutgoingMessage, 16),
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

		out, err := h.SaveMessage(in, c.userID)
		if err != nil {
			fmt.Printf("failed to save message: %v", err)
			continue
		}
		h.Broadcast(out)
	}
}
