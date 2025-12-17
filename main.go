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
	http.HandleFunc("/api/profile", handlers.GetUserProfileHandler)
	http.HandleFunc("/api/posts", handlers.GetPostsHandler)
	http.HandleFunc("/api/posts/create", handlers.CreatedPostsHandler)
	http.HandleFunc("/api/categories", handlers.GetCategoriesHandler)
	http.HandleFunc("/api/vote", handlers.VoteHandler)
	http.HandleFunc("/api/votes", handlers.GetVotesHandler)
	http.HandleFunc("/api/comments", handlers.GetCommentsHandler)
	http.HandleFunc("/api/comments/create", handlers.CreateCommentHandler)
	http.HandleFunc("/api/comments/count", handlers.GetCommentCountHandler)
	http.HandleFunc("/", handlers.IndexHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)
	http.HandleFunc("/r/", handlers.SubForumHandler)

	// Websockets/Private messages
	http.HandleFunc("/api/conversations", handlers.GetConversationsMain)
	http.HandleFunc("/api/messages", handlers.GetMessagesMain)
	http.HandleFunc("/ws", handlers.HandleWebSocketMain)

	log.Println("Listening on :7777 http://localhost:7777")
	log.Fatal(http.ListenAndServe(":7777", nil))
}
