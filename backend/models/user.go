package models

import (
	"crypto/rand"
	"encoding/hex"
	"net/mail"
	"real-time-forum/backend/database"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Session struct {
	ID        string    `json:"id"`
	UserID    int       `json:"user_id"`
	Username  string    `json:"username"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Validate registration input
func ValidateRegistration(email, username, firstName, lastName, gender, password, confirmPassword string, age int) []string {
	var errors []string

	if strings.TrimSpace(email) == "" {
		errors = append(errors, "Email is required")
	}

	if !IsEmail(email) {
		errors = append(errors, "Invalid email format")
	}

	if strings.TrimSpace(username) == "" {
		errors = append(errors, "Username is required")
	}

	if strings.TrimSpace(username) != "" && len(strings.TrimSpace(username)) < 3 {
		errors = append(errors, "Username must be at least 3 characters")
	}

	if strings.TrimSpace(firstName) == "" {
		errors = append(errors, "First name is required")
	}

	if strings.TrimSpace(lastName) == "" {
		errors = append(errors, "Last name is required")
	}

	if age < 13 {
		errors = append(errors, "You must be at least 13 years old to register")
	}

	if strings.TrimSpace(password) == "" {
		errors = append(errors, "Password is required")
	}

	if len(strings.TrimSpace(password)) < 8 {
		errors = append(errors, "Password must be at least 8 characters")
	}

	if password != confirmPassword {
		errors = append(errors, "Passwords do not match")
	}

	if usernameTaken, _ := database.IsUsernameTaken(username); usernameTaken {
		errors = append(errors, "Nickname is already used")
	}

	if emailTaken, _ := database.IsEmailTaken(email); emailTaken {
		errors = append(errors, "Email is already used")
	}

	return errors
}

// Validate login input
func ValidateLogin(identifier, password string) []string {
	var errors []string

	if strings.TrimSpace(identifier) == "" {
		errors = append(errors, "Username or email is required")
	}

	if strings.TrimSpace(password) == "" {
		errors = append(errors, "Password is required")
	}

	return errors
}

// Hash password
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// Check password
func CheckPassword(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// Generate session ID
func GenerateSessionID() (string, error) {
	return randomHex(32)
}

// Check if email is valid
func IsEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

// Check if session is expired
func IsSessionExpired(expires time.Time) bool {
	return !expires.IsZero() && time.Now().After(expires)
}

// Helper function for session ID generation
func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
