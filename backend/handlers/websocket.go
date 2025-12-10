package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"real-time-forum/backend/database"
	"real-time-forum/backend/websocket"

	ws "github.com/gorilla/websocket"
)

var (
	upgrader = ws.Upgrader{
		ReadBufferSize:    1024,
		WriteBufferSize:   1024,
		EnableCompression: false,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
		Subprotocols: []string{},
	}
	hub *websocket.Hub
)

// InitWebSocket initializes the WebSocket hub
func InitWebSocket(database *sql.DB) {
	hub = websocket.NewHub()
	websocket.SetDatabase(database)
	go hub.Run()
	log.Println("WebSocket hub initialized and running")
}

// HandleWebSocket handles WebSocket connection requests
func HandleWebSocket(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		log.Printf("No session_id cookie found: %v", err)
		http.Error(w, "Unauthorized - No session cookie", http.StatusUnauthorized)
		return
	}

	var userID int

	query := `
		SELECT user_id FROM sessions 
		WHERE id = ? AND expires_at > datetime('now')
	`
	err = db.QueryRow(query, cookie.Value).Scan(&userID)

	if err != nil {
		log.Printf("Invalid session: %v", err)
		http.Error(w, "Unauthorized - Invalid session", http.StatusUnauthorized)
		return
	}

	// log.Printf("User ID from session: %d", userID)

	w.Header().Set("Sec-WebSocket-Version", "13")

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}

	// log.Printf("WebSocket connection established for user ID: %d", userID)

	client := websocket.NewClient(hub, conn, userID)
	hub.Register <- client

	// Start goroutines for reading and writing
	go client.WritePump()
	go client.ReadPump()
}

func HandleWebSocketMain(w http.ResponseWriter, r *http.Request) {
	HandleWebSocket(w, r, database.DB)
}

func GetHub() *websocket.Hub {
	return hub
}
