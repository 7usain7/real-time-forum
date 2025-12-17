package websocket

import (
	"database/sql"
	"log"
	"time"
)

type Message struct {
	Type       string                 `json:"type"`
	SenderID   int                    `json:"sender_id,omitempty"`
	ReceiverID int                    `json:"receiver_id,omitempty"`
	Content    string                 `json:"content,omitempty"`
	Timestamp  time.Time              `json:"timestamp,omitempty"`
	Data       map[string]interface{} `json:"data,omitempty"`
}

var db *sql.DB

func SetDatabase(database *sql.DB) {
	db = database
	// log.Println("Database set for websocket package")
}

func HandleIncomingMessage(hub *Hub, msg *Message) {
	// log.Printf("Handling message type: %s from user %d", msg.Type, msg.SenderID)

	switch msg.Type {
	case "chat_message":
		handleChatMessage(hub, msg)
	case "typing":
		handleTypingIndicator(hub, msg)
	case "mark_read":
		handleMarkRead(msg)
	default:
		log.Printf("Unknown message type: %s", msg.Type)
	}
}

func handleChatMessage(hub *Hub, msg *Message) {
	// log.Printf("Saving chat message from %d to %d: %s", msg.SenderID, msg.ReceiverID, msg.Content)

	if db == nil {
		log.Println("ERROR: Database is nil!")
		return
	}

	const maxMessageLength = 8192
	if len(msg.Content) > maxMessageLength {
		log.Printf("ERROR: Message exceeds maximum length (%d > %d)", len(msg.Content), maxMessageLength)
		return
	}

	// Save message to database
	result, err := db.Exec(`
		INSERT INTO messages (sender_id, receiver_id, content, created_at, is_read)
		VALUES (?, ?, ?, ?, ?)
	`, msg.SenderID, msg.ReceiverID, msg.Content, time.Now(), 0)

	if err != nil {
		log.Printf("ERROR saving message to database: %v", err)
		return
	}

	messageID, err := result.LastInsertId()
	if err != nil {
		log.Printf("ERROR getting last insert ID: %v", err)
		return
	}

	// log.Printf("Message saved with ID: %d", messageID)

	msg.Timestamp = time.Now()

	// Get sender username - use nickname column
	var senderName string
	err = db.QueryRow("SELECT username FROM users WHERE id = ?", msg.SenderID).Scan(&senderName)
	if err != nil {
		log.Printf("ERROR getting sender name: %v", err)
		// Try with username column as fallback
		err = db.QueryRow("SELECT username FROM users WHERE id = ?", msg.SenderID).Scan(&senderName)
		if err != nil {
			log.Printf("ERROR getting sender name (username): %v", err)
			senderName = "User"
		}
	}

	// log.Printf("Sender name: %s (ID: %d)", senderName, msg.SenderID)

	// Get receiver username too
	var receiverName string
	db.QueryRow("SELECT username FROM users WHERE id = ?", msg.ReceiverID).Scan(&receiverName)

	// Send to receiver
	outMsg := &Message{
		Type:       "chat_message",
		SenderID:   msg.SenderID,
		ReceiverID: msg.ReceiverID,
		Content:    msg.Content,
		Timestamp:  msg.Timestamp,
		Data: map[string]interface{}{
			"id":            messageID,
			"sender_name":   senderName,
			"receiver_name": receiverName,
		},
	}

	// log.Printf("Broadcasting message to receiver %d", msg.ReceiverID)
	hub.broadcast <- outMsg

	// Also send confirmation back to sender
	confirmMsg := &Message{
		Type:       "message_sent",
		SenderID:   msg.SenderID,
		ReceiverID: msg.ReceiverID,
		Content:    msg.Content,
		Timestamp:  msg.Timestamp,
		Data: map[string]interface{}{
			"id":            messageID,
			"sender_name":   senderName,
			"receiver_name": receiverName,
		},
	}

	// Send back to sender
	confirmMsg.ReceiverID = msg.SenderID
	// log.Printf("Sending confirmation to sender %d", msg.SenderID)
	hub.broadcast <- confirmMsg
}

func handleTypingIndicator(hub *Hub, msg *Message) {
	// log.Printf("User %d is typing to %d", msg.SenderID, msg.ReceiverID)

	// Forward typing indicator to receiver
	typingMsg := &Message{
		Type:       "typing",
		SenderID:   msg.SenderID,
		ReceiverID: msg.ReceiverID,
		Data: map[string]interface{}{
			"is_typing": true,
		},
	}
	hub.broadcast <- typingMsg
}

func handleMarkRead(msg *Message) {
	// log.Printf("Marking messages as read from %d to receiver", msg.SenderID)

	if db == nil {
		log.Println("ERROR: Database is nil for mark_read!")
		return
	}

	// Mark messages as read
	_, err := db.Exec(`
		UPDATE messages 
		SET is_read = 1
		WHERE sender_id = ? AND receiver_id = ? AND is_read = 0
	`, msg.SenderID, msg.ReceiverID)

	if err != nil {
		log.Printf("ERROR marking messages as read: %v", err)
		return
	}

	// _, _ := result.RowsAffected()
	// log.Printf("Marked %d messages as read", rowsAffected)
}
