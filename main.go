package main

import (
	"log"
	"net/http"
	"real-time-forum/backend/database"
	"real-time-forum/backend/handlers"
)

func main() {
	database.InitDB()
	defer database.DB.Close()

	handlers.InitWebSocket(database.DB)

	fs := http.FileServer(http.Dir("frontend"))
	http.Handle("/css/", fs)
	http.Handle("/js/", fs)
	http.Handle("/assets/", fs)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./frontend/static"))))

	http.HandleFunc("/api/auth/status", handlers.AuthStatusHandler)
	http.HandleFunc("/api/reg/valid", handlers.ValidRegistrationHandler)
	http.HandleFunc("/", handlers.IndexHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)

	// Websockets/Private messages
	http.HandleFunc("/api/conversations", handlers.GetConversationsMain)
	http.HandleFunc("/api/messages", handlers.GetMessagesMain)
	http.HandleFunc("/ws", handlers.HandleWebSocketMain)

	log.Println("Listening on :8080 http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
