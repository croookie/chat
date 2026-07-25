package chat

import (
	"fmt"
	"github.com/coder/websocket"
	"github.com/croookie/chatapp/internal/hub"
	"net/http"
)

func NewHandler(h *hub.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			fmt.Println("couldn't handle ws request")
			return
		}
		defer conn.CloseNow()

		c := hub.NewClient(conn)
		h.Register(c)

		go c.WritePump()
		c.ReadPump(h)
	}
}
