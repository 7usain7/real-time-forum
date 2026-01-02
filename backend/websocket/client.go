package websocket

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period (must be less than pongWait)
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer
	maxMessageSize = 8192 + 1024
)

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan *Message
	UserID int
}

func NewClient(hub *Hub, conn *websocket.Conn, userID int) *Client {
	return &Client{
		hub:    hub,
		conn:   conn,
		send:   make(chan *Message, 256),
		UserID: userID,
	}
}

// readPump pumps messages from the websocket connection to the hub
func (c *Client) ReadPump() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("PANIC in ReadPump for user %d: %v", c.UserID, r)
		}
		c.hub.unregister <- c
		c.conn.Close()
		// log.Printf("Client %d ReadPump closed", c.UserID)
	}()

	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error for user %d: %v", c.UserID, err)
			}
			break
		}

		// log.Printf("Received message from user %d: %s", c.UserID, string(message))

		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("Error unmarshaling message from user %d: %v", c.UserID, err)
			continue
		}

		// Set sender ID from the client
		msg.SenderID = c.UserID

		// log.Printf("Parsed message: Type=%s, Receiver=%d, Content=%s", msg.Type, msg.ReceiverID, msg.Content)

		// Handle the message based on type
		HandleIncomingMessage(c.hub, &msg)
	}
}

// writePump pumps messages from the hub to the websocket connection
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// The hub closed the channel
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// Check if message is a chat message and if receiver is online
			if message.Type == "chat_message" && message.ReceiverID > 0 {
				if !c.hub.IsUserOnline(message.ReceiverID) {
					// Receiver is offline, send error message back to sender
					errorMsg := &Message{
						Type: "error",
						Data: map[string]interface{}{
							"message": "Cannot send message: User is offline",
						},
					}
					select {
					case c.send <- errorMsg:
					default:
					}
					continue
				}
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}

			data, err := json.Marshal(message)
			if err != nil {
				log.Printf("error marshaling message: %v", err)
				w.Close()
				continue
			}

			w.Write(data)

			// Add queued messages to the current websocket message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				msg := <-c.send
				data, err := json.Marshal(msg)
				if err != nil {
					log.Printf("error marshaling queued message: %v", err)
					continue
				}
				w.Write(data)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
