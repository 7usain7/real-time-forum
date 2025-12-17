package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"real-time-forum/backend/config"
	"real-time-forum/backend/database"
	"strconv"
	"time"
)

type Conversation struct {
	UserID        int    `json:"user_id"`
	Username      string `json:"username"`
	LastMessage   string `json:"last_message"`
	LastMessageAt string `json:"last_message_at"`
	UnreadCount   int    `json:"unread_count"`
	IsOnline      bool   `json:"is_online"`
}

type MessageWithUser struct {
	ID           int       `json:"id"`
	SenderID     int       `json:"sender_id"`
	SenderName   string    `json:"sender_name"`
	ReceiverID   int       `json:"receiver_id"`
	ReceiverName string    `json:"receiver_name"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"created_at"`
	IsRead       bool      `json:"is_read"`
}

// GetConversations returns all conversations for the current user
func GetConversations(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := getUserIDFromSession(r, db)
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	query := `
SELECT 
    u.id, u.username,
    COALESCE(MAX(m.created_at), '1970-01-01 00:00:00') AS LastMessageAt,
    COALESCE((SELECT m2.content FROM messages m2 WHERE (m2.sender_id = u.id AND m2.receiver_id = ?) 
    OR (m2.sender_id = ? AND m2.receiver_id = u.id)
    ORDER BY m2.created_at DESC LIMIT 1), '') AS LastMessage,
	COUNT(CASE WHEN m.receiver_id = ? AND m.is_read = 0 THEN 1 END) AS UnreadCount
	FROM users u
	LEFT JOIN messages m ON (
    (m.sender_id = u.id AND m.receiver_id = ?) OR
    (m.sender_id = ? AND m.receiver_id = u.id))
	WHERE u.id != ?
	GROUP BY u.id
	ORDER BY LastMessageAt DESC, u.username ASC;
	`

	rows, err := db.Query(query, userID, userID, userID, userID, userID, userID)
	if err != nil {
		http.Error(w, "Failed to fetch conversations: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	conversations := []Conversation{}
	for rows.Next() {
		var conv Conversation
		err := rows.Scan(
			&conv.UserID,
			&conv.Username,
			&conv.LastMessageAt,
			&conv.LastMessage,
			&conv.UnreadCount,
		)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}

		if hub != nil {
			conv.IsOnline = hub.IsUserOnline(conv.UserID)
		}

		conversations = append(conversations, conv)
	}

	if conversations == nil {
		conversations = []Conversation{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(conversations)
}

func GetConversationsMain(w http.ResponseWriter, r *http.Request) {
	GetConversations(w, r, database.DB)
}

// GetMessages returns messages between current user and another user
func GetMessages(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := getUserIDFromSession(r, db)
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	otherUserIDStr := r.URL.Query().Get("user_id")
	if otherUserIDStr == "" {
		http.Error(w, "user_id parameter is required", http.StatusBadRequest)
		return
	}

	otherUserID, err := strconv.Atoi(otherUserIDStr)
	if err != nil {
		http.Error(w, "Invalid user_id", http.StatusBadRequest)
		return
	}

	offsetStr := r.URL.Query().Get("offset")
	offset := 0
	if offsetStr != "" {
		offset, _ = strconv.Atoi(offsetStr)
	}

	limit := 10

	query := `
		SELECT 
			m.id,
			m.sender_id,
			sender.username as sender_name,
			m.receiver_id,
			receiver.username as receiver_name,
			m.content,
			m.created_at,
			m.is_read
		FROM messages m
		JOIN users sender ON m.sender_id = sender.id
		JOIN users receiver ON m.receiver_id = receiver.id
		WHERE (m.sender_id = ? AND m.receiver_id = ?)
		   OR (m.sender_id = ? AND m.receiver_id = ?)
		ORDER BY m.created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := db.Query(query, userID, otherUserID, otherUserID, userID, limit, offset)
	if err != nil {
		http.Error(w, "Failed to fetch messages: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	messages := []MessageWithUser{}
	for rows.Next() {
		var msg MessageWithUser
		err := rows.Scan(
			&msg.ID,
			&msg.SenderID,
			&msg.SenderName,
			&msg.ReceiverID,
			&msg.ReceiverName,
			&msg.Content,
			&msg.CreatedAt,
			&msg.IsRead,
		)
		if err != nil {
			continue
		}
		messages = append(messages, msg)
	}

	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	// Mark messages from the other user as read
	updateQuery := `
		UPDATE messages 
		SET is_read = 1
		WHERE sender_id = ? AND receiver_id = ? AND is_read = 0
	`
	_, err = db.Exec(updateQuery, otherUserID, userID)
	if err != nil {
		config.WriteErrorLog("error.log", "Couldn't update read messages || "+err.Error())
	}

	if messages == nil {
		messages = []MessageWithUser{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

func GetMessagesMain(w http.ResponseWriter, r *http.Request) {
	GetMessages(w, r, database.DB)
}

// getUserIDFromSession retrieves the user ID from the session cookie
func getUserIDFromSession(r *http.Request, db *sql.DB) int {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0
	}

	var userID int
	query := `
		SELECT user_id FROM sessions 
		WHERE id = ? AND expires_at > datetime('now')
	`
	err = db.QueryRow(query, cookie.Value).Scan(&userID)
	if err != nil {
		return 0
	}

	return userID
}
