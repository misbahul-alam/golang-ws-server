package chat

import "sync"

type Hub struct {
	clients map[*Client]bool
	mu      sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*Client]bool),
	}
}

func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c] = true
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.Send)
	}
}

func (h *Hub) Broadcast(message []byte, sender *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for c := range h.clients {
		if c != sender {
			select {
			case c.Send <- message:
			default:
			}
		}
	}
}
