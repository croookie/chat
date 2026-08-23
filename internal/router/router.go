package router

import (
	"net/http"

	"github.com/croookie/chatapp/internal/api/register"
	"github.com/croookie/chatapp/internal/chat"
	"github.com/croookie/chatapp/internal/hub"
	"github.com/jackc/pgx/v5/pgxpool"
)

func New(h *hub.Hub, pool *pgxpool.Pool) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/chat", chat.NewHandler(h, pool))
	mux.HandleFunc("/register", register.NewHandler(pool))

	return mux
}
