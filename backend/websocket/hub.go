package websocket

import (
	"sync"
)

type Hub struct {
	// Registered clients by user ID
	clients map[int]*Client

	// Register requests from clients
	Register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Broadcast messages to specific user
	broadcast chan *Message

	// Mutex for thread-safe operations
	mu sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[int]*Client),
		Register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *Message, 256),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.clients[client.UserID] = client
			h.mu.Unlock()
			// Notify all clients about user coming online
			h.broadcastUserStatus(client.UserID, true)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.UserID]; ok {
				delete(h.clients, client.UserID)
				close(client.send)
			}
			h.mu.Unlock()
			// Notify all clients about user going offline
			h.broadcastUserStatus(client.UserID, false)

		case message := <-h.broadcast:
			h.sendToUser(message)
		}
	}
}

func (h *Hub) sendToUser(message *Message) {
	h.mu.RLock()
	client, ok := h.clients[message.ReceiverID]
	h.mu.RUnlock()

	if ok {
		select {
		case client.send <- message:
		default:
			// Client's send channel is full, close it
			h.mu.Lock()
			close(client.send)
			delete(h.clients, client.UserID)
			h.mu.Unlock()
		}
	}
}

func (h *Hub) broadcastUserStatus(userID int, isOnline bool) {
	statusMsg := &Message{
		Type: "user_status",
		Data: map[string]interface{}{
			"user_id":   userID,
			"is_online": isOnline,
		},
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for id, client := range h.clients {
		if id != userID {
			select {
			case client.send <- statusMsg:
			default:
			}
		}
	}
}

func (h *Hub) IsUserOnline(userID int) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[userID]
	return ok
}

func (h *Hub) GetOnlineUsers() []int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	users := make([]int, 0, len(h.clients))
	for userID := range h.clients {
		users = append(users, userID)
	}
	return users
}
