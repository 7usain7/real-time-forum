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

	fs := http.FileServer(http.Dir("frontend"))
	http.Handle("/css/", fs)
	http.Handle("/js/", fs)
	http.Handle("/assets/", fs)

	http.HandleFunc("/api/auth/status", handlers.AuthStatusHandler)
	http.HandleFunc("/api/reg/valid", handlers.ValidRegistrationHandler)
	http.HandleFunc("/api/posts", handlers.GetPostsHandler)
	http.HandleFunc("/api/posts/create", handlers.CreatedPostsHandler)
	http.HandleFunc("/api/vote", handlers.VoteHandler)
	http.HandleFunc("/api/votes", handlers.GetVotesHandler)
	http.HandleFunc("/api/comments", handlers.GetCommentsHandler)
	http.HandleFunc("/api/comments/create", handlers.CreateCommentHandler)
	http.HandleFunc("/api/comments/count", handlers.GetCommentCountHandler)
	http.HandleFunc("/", handlers.IndexHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)

	// Serve from frontend/static directory
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./frontend/static"))))

	log.Println("Listening on :8080 http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
