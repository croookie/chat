package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/croookie/chatapp/internal/auth"
	"github.com/croookie/chatapp/internal/hub"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewHandler(h *hub.Hub, pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			fmt.Println("couldn't handle ws request")
			return
		}
		defer conn.CloseNow()

		var env hub.Envelope
		if err := wsjson.Read(context.Background(), conn, &env); err != nil {
			fmt.Printf("error reading message: %v\n", err)
			conn.Close(websocket.StatusInvalidFramePayloadData, "invalid message")
			return
		}

		if env.Op != hub.Auth {
			fmt.Println("envelope op not auth, rejecting")
			conn.Close(websocket.StatusInvalidFramePayloadData, "unauthorized action")
			return
		}

		var authPayload hub.AuthPayload
		if err := json.Unmarshal(env.Payload, &authPayload); err != nil {
			fmt.Printf("invalid auth payload: %v\n", err)
			conn.Close(websocket.StatusInvalidFramePayloadData, "invalid auth payload")
			return
		}

		secretKey := []byte(os.Getenv("JWT_SECRET"))
		userID, err := auth.Authenticate(authPayload.Token, secretKey)
		if err != nil {
			fmt.Println(err)
			return
		}

		c := hub.NewClient(userID, conn)
		h.Register(c)

		fmt.Printf("user %v successfully authenticated in /chat", userID)

		go c.WritePump()
		c.ReadPump(h)
	}
}
