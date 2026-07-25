package router

import (
	"github.com/croookie/chatapp/internal/chat"
	"github.com/croookie/chatapp/internal/hub"
	"net/http"
)

func New(h *hub.Hub) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/chat", chat.NewHandler(h))

	return mux
}
