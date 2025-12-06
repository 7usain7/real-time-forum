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
	http.HandleFunc("/", handlers.IndexHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	log.Println("Listening on :8080 http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
