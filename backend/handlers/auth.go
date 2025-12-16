package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"real-time-forum/backend/config"
	"real-time-forum/backend/database"
	"real-time-forum/backend/models"
	"strconv"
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

	username := strings.TrimSpace(r.FormValue("nickname"))
	email := strings.TrimSpace(r.FormValue("email"))
	firstName := strings.TrimSpace(r.FormValue("first_name"))
	lastName := strings.TrimSpace(r.FormValue("last_name"))
	age, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("age")))
	gender := strings.TrimSpace(r.FormValue("gender"))
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirm_password")

	// Use model validation
	if validationErrors := models.ValidateRegistration(email, username, firstName, lastName, gender, password, confirmPassword, age); len(validationErrors) > 0 {
		sessionID := getSessionID(r)
		if sessionID != "" {
			SetValidationErrors(sessionID, validationErrors)
		} else {
			Errors = validationErrors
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
		if usernameExists {
			Errors = append(Errors, ErrorMessages["username_taken"])
		}
		if emailExists {
			Errors = append(Errors, ErrorMessages["email_registered"])
		}
		renderPage(w, r, "register", nil)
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
	_, err = database.CreateUser(email, username, firstName, lastName, age, gender, hash)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to create user: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func LoginPOST(w http.ResponseWriter, r *http.Request) {
	// Check if request is JSON (from SPA)
	isJSON := strings.Contains(r.Header.Get("Content-Type"), "application/json")

	var identifier, password string

	if isJSON {
		var requestData struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}

		if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]any{
				"errors": []string{"Invalid request format"},
			})
			return
		}

		identifier = strings.TrimSpace(requestData.Username)
		password = requestData.Password
	} else {
		// Handle form submission
		if err := r.ParseForm(); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			config.WriteErrorLog("error.log", "failed to parse form: "+err.Error())
			renderPage(w, r, "error", config.InternalServerError)
			return
		}

		identifier = strings.TrimSpace(r.FormValue("username"))
		password = r.FormValue("password")
	}

	// Use model validation
	if validationErrors := models.ValidateLogin(identifier, password); len(validationErrors) > 0 {
		if isJSON {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]any{
				"errors": validationErrors,
			})
		} else {
			sessionID := getSessionID(r)
			if sessionID != "" {
				SetValidationErrors(sessionID, validationErrors)
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		}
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
		if isJSON {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]any{
				"errors": []string{ErrorMessages["invalid_credentials"]},
			})
		} else {
			w.WriteHeader(http.StatusUnauthorized)
			Errors = append(Errors, ErrorMessages["invalid_credentials"])
			renderPage(w, r, "login", Errors)
		}
		return
	}

	if err != nil {
		if isJSON {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]any{
				"errors": []string{"Database error"},
			})
		} else {
			w.WriteHeader(http.StatusInternalServerError)
			config.WriteErrorLog("error.log", "database error during login: "+err.Error())
			renderPage(w, r, "error", config.InternalServerError)
		}
		return
	}

	// Check password using model
	if !models.CheckPassword(hash, password) {
		if isJSON {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]any{
				"errors": []string{ErrorMessages["invalid_credentials"]},
			})
		} else {
			w.WriteHeader(http.StatusUnauthorized)
			Errors = append(Errors, ErrorMessages["invalid_credentials"])
			renderPage(w, r, "login", Errors)
		}
		return
	}

	// Generate session ID using model
	sessionid, err := models.GenerateSessionID()
	if err != nil {
		if isJSON {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]any{
				"errors": []string{"Failed to create session"},
			})
		} else {
			w.WriteHeader(http.StatusInternalServerError)
			config.WriteErrorLog("error.log", "failed to generate session ID: "+err.Error())
			renderPage(w, r, "error", config.InternalServerError)
		}
		return
	}

	expires := time.Now().Add(24 * time.Hour)

	// Create session
	err = database.CreateSession(sessionid, userID, expires.UTC())
	if err != nil {
		if isJSON {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]any{
				"errors": []string{"Failed to create session"},
			})
		} else {
			w.WriteHeader(http.StatusInternalServerError)
			config.WriteErrorLog("error.log", "failed to create session: "+err.Error())
			renderPage(w, r, "error", config.InternalServerError)
		}
		return
	}

	// Get username for cookie
	var username string
	database.DB.QueryRow(`SELECT username FROM users WHERE id = ?`, userID).Scan(&username)

	// Set cookies
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionid,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expires,
	})

	if isJSON {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{
			"success":  true,
			"username": username,
		})
	} else {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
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
	sessionID := getSessionID(r)
	var validationErrors []string

	if sessionID != "" {
		validationErrors = GetValidationErrors(sessionID)
		ClearValidationErrors(sessionID)
	} else {
		validationErrors = Errors
		Errors = []string{}
	}

	if username != "" {
		json.NewEncoder(w).Encode(map[string]any{
			"authenticated": true,
			"username":      username,
			"errors":        validationErrors,
		})
	} else {
		json.NewEncoder(w).Encode(map[string]any{
			"authenticated": false,
			"errors":        validationErrors,
		})
	}
}

func ValidRegistrationHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var requestData struct {
		Email    string `json:"email"`
		Username string `json:"username"`
	}

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	validationErrors := []string{}

	emailTaken, err := database.IsEmailTaken(requestData.Email)
	if emailTaken || err != nil {
		validationErrors = append(validationErrors, "Email is already registered")
	}

	usernameTaken, err := database.IsUsernameTaken(requestData.Username)
	if usernameTaken || err != nil {
		validationErrors = append(validationErrors, "Nickname is already taken")
	}

	json.NewEncoder(w).Encode(map[string]any{
		"valid":  len(validationErrors) == 0,
		"errors": validationErrors,
	})
}

func GetUserProfileHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get user from session
	sessionID := getSessionID(r)
	if sessionID == "" {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Not authenticated",
		})
		return
	}

	userID, _, expires, err := database.GetSession(sessionID)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Invalid session",
		})
		return
	}

	if models.IsSessionExpired(expires) {
		database.DeleteSession(sessionID)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Session expired",
		})
		return
	}

	// Get user profile
	profile, err := database.GetUserProfileByID(userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Failed to fetch profile",
		})
		return
	}

	json.NewEncoder(w).Encode(profile)
}
