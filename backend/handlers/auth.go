package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"real-time-forum/backend/config"
	"real-time-forum/backend/database"
	"real-time-forum/backend/models"
	"strings"
	"time"
)

// LoginHandler handles login page
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if CurrentUsername(r) != "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if r.Method == http.MethodPost {
		LoginPOST(w, r)
		return
	}

	renderPage(w, r, "index", "login")
}

// RegisterHandler handles user registration
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if CurrentUsername(r) != "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if r.Method == http.MethodPost {
		RegisterPOST(w, r)
		return
	}
	renderPage(w, r, "register", nil)
}

func RegisterPOST(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		renderPage(w, r, "error", config.BadRequest)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	// Use model validation
	if validationErrors := models.ValidateRegistration(email, username, password); len(validationErrors) > 0 {
		sessionID := getSessionID(r)
		if sessionID != "" {
			SetValidationErrors(sessionID, validationErrors)
		}
		http.Redirect(w, r, "/register", http.StatusSeeOther)
		return
	}

	// Check if user already exists
	usernameExists, emailExists, err := database.CheckUserExists(username, email)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "database error during registration: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	if usernameExists || emailExists {
		w.WriteHeader(http.StatusConflict)
		if emailExists {
			renderPage(w, r, "register", "Email already in use")
		} else {
			renderPage(w, r, "register", "Username already in use")
		}
		return
	}

	// Hash password using model
	hash, err := models.HashPassword(password)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to hash password: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	// Create user
	_, err = database.CreateUser(email, username, hash)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to create user: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func LoginPOST(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to parse form: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	identifier := strings.TrimSpace(r.FormValue("username")) // Your form uses "username" field
	password := r.FormValue("password")

	// Use model validation
	if validationErrors := models.ValidateLogin(identifier, password); len(validationErrors) > 0 {
		sessionID := getSessionID(r)
		if sessionID != "" {
			SetValidationErrors(sessionID, validationErrors)
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Try to get user by username or email
	var userID int
	var hash string

	// First try username
	err := database.DB.QueryRow(`SELECT id, password_hash FROM users WHERE username = ?`, identifier).Scan(&userID, &hash)

	// If not found by username, try email
	if err == sql.ErrNoRows && models.IsEmail(identifier) {
		err = database.DB.QueryRow(`SELECT id, password_hash FROM users WHERE email = ?`, identifier).Scan(&userID, &hash)
	}

	if err == sql.ErrNoRows {
		w.WriteHeader(http.StatusUnauthorized)
		renderPage(w, r, "login", "Invalid username or password")
		return
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "database error during login: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	// Check password using model
	if !models.CheckPassword(hash, password) {
		w.WriteHeader(http.StatusUnauthorized)
		renderPage(w, r, "login", "Invalid username or password")
		return
	}

	// Generate session ID using model
	sessionid, err := models.GenerateSessionID()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to generate session ID: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	expires := time.Now().Add(24 * time.Hour)

	// Create session
	err = database.CreateSession(sessionid, userID, expires.UTC())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to create session: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	// Get username for cookie
	var username string
	database.DB.QueryRow(`SELECT username FROM users WHERE id = ?`, userID).Scan(&username)

	// Set cookies
	http.SetCookie(w, &http.Cookie{
		Name:     "session_user",
		Value:    username,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionid,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expires,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		renderPage(w, r, "error", config.MethodNotAllowed)
		return
	}

	c, err := r.Cookie("session_id")
	if err == nil && c.Value != "" {
		database.DeleteSession(c.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// CurrentUsername checks if user is logged in
func CurrentUsername(r *http.Request) string {
	c, err := r.Cookie("session_id")
	if err != nil || c.Value == "" {
		return ""
	}

	_, username, expires, err := database.GetSession(c.Value)
	if err != nil {
		return ""
	}

	if models.IsSessionExpired(expires) {
		database.DeleteSession(c.Value)
		return ""
	}

	return username
}

// getSessionID gets session ID from cookie
func getSessionID(r *http.Request) string {
	c, err := r.Cookie("session_id")
	if err != nil || c.Value == "" {
		return ""
	}
	return c.Value
}

func AuthStatusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	username := CurrentUsername(r)

	if username != "" {
		json.NewEncoder(w).Encode(map[string]any{
			"authenticated": true,
			"username":      username,
		})
	} else {
		json.NewEncoder(w).Encode(map[string]any{
			"authenticated": false,
		})
	}
}
