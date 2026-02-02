package ws

import (
	"sync"

	"github.com/gofiber/websocket/v2"
)

type Hub struct {
	clients map[string]*websocket.Conn // userID -> conn
	mu      sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]*websocket.Conn),
	}
}

func (h *Hub) Register(userID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[userID] = conn
}

func (h *Hub) Unregister(userID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, userID)
}

func (h *Hub) SendTo(userID string, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if conn, ok := h.clients[userID]; ok {
		conn.WriteMessage(websocket.TextMessage, message)
	}
}
