package database

import (
	"database/sql"
	"fmt"
	"time"
)

// User Queries - return actual values, not sql.Row
func GetUserByEmail(email string) (int, string, string, string, time.Time, error) {
	var id int
	var username, emailVal, passwordHash string
	var createdAt time.Time

	err := DB.QueryRow(`SELECT id, email, username, password_hash, created_at FROM users WHERE email = ?`, email).Scan(
		&id, &emailVal, &username, &passwordHash, &createdAt)
	return id, emailVal, username, passwordHash, createdAt, err
}

func GetUserByUsername(username string) (int, string, string, string, time.Time, error) {
	var id int
	var email, usernameVal, passwordHash string
	var createdAt time.Time

	err := DB.QueryRow(`SELECT id, email, username, password_hash, created_at FROM users WHERE username = ?`, username).Scan(
		&id, &email, &usernameVal, &passwordHash, &createdAt)
	return id, email, usernameVal, passwordHash, createdAt, err
}

func GetUserByID(id int) (string, string, string, time.Time, error) {
	var email, username, passwordHash string
	var createdAt time.Time

	err := DB.QueryRow(`SELECT email, username, password_hash, created_at FROM users WHERE id = ?`, id).Scan(
		&email, &username, &passwordHash, &createdAt)
	return email, username, passwordHash, createdAt, err
}

// Get user profile information
func GetUserProfileByID(id int) (map[string]interface{}, error) {
	var email, username, firstName, lastName, gender string
	var age int
	var createdAt time.Time

	err := DB.QueryRow(`
		SELECT email, username, first_name, last_name, age, gender, created_at
		FROM users WHERE id = ?`, id).Scan(
		&email, &username, &firstName, &lastName, &age, &gender, &createdAt)

	if err != nil {
		return nil, err
	}

	profile := map[string]interface{}{
		"email":      email,
		"username":   username,
		"first_name": firstName,
		"last_name":  lastName,
		"age":        age,
		"gender":     gender,
		"created_at": createdAt,
	}

	return profile, nil
}

func CreateUser(email, nickname, firstName, lastName string, age int, gender, passwordHash string) (int, error) {
	fmt.Printf("Creating user: %s (%s) - %s %s, Age: %d, Gender: %s\n",
		email, nickname, firstName, lastName, age, gender)

	result, err := DB.Exec(
		`INSERT INTO users (email, username, first_name, last_name, age, gender, password_hash) 
         VALUES (?, ?, ?, ?, ?, ?, ?)`,
		email, nickname, firstName, lastName, age, gender, passwordHash,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create user: %w", err)
	}

	id, err := result.LastInsertId()
	return int(id), err
}

func CheckUserExists(username, email string) (bool, bool, error) {
	var usernameCount, emailCount int

	// Check username
	err := DB.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, username).Scan(&usernameCount)
	if err != nil {
		return false, false, err
	}

	// Check email
	err = DB.QueryRow(`SELECT COUNT(*) FROM users WHERE email = ?`, email).Scan(&emailCount)
	if err != nil {
		return false, false, err
	}

	return usernameCount > 0, emailCount > 0, nil
}

// Session Queries
func CreateSession(sessionID string, userID int, expiresAt time.Time) error {
	_, err := DB.Exec(
		`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`,
		sessionID, userID, expiresAt,
	)
	return err
}

func GetSession(sessionID string) (int, string, time.Time, error) {
	var userID int
	var username string
	var expiresAt time.Time

	err := DB.QueryRow(`
		SELECT s.user_id, u.username, s.expires_at 
		FROM sessions s 
		JOIN users u ON s.user_id = u.id 
		WHERE s.id = ?`,
		sessionID,
	).Scan(&userID, &username, &expiresAt)

	return userID, username, expiresAt, err
}

func DeleteSession(sessionID string) error {
	_, err := DB.Exec(`DELETE FROM sessions WHERE id = ?`, sessionID)
	return err
}

// Post Queries (keeping your existing pattern)
func GetAllPosts() (*sql.Rows, error) {
	rows, err := DB.Query(`
		SELECT p.id, p.user_id, p.title, p.body, p.created_at, u.username 
		FROM posts p 
		JOIN users u ON p.user_id = u.id 
		ORDER BY p.created_at DESC`,
	)
	return rows, err
}

// Category Queries
func GetAllCategories() (*sql.Rows, error) {
	return DB.Query(`SELECT id, name FROM categories ORDER BY name`)
}

func IsEmailTaken(email string) (bool, error) {
	var count int
	err := DB.QueryRow(`SELECT COUNT(*) FROM users WHERE email = ?`, email).Scan(&count)
	return count > 0, err
}

func IsUsernameTaken(username string) (bool, error) {
	var count int
	err := DB.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, username).Scan(&count)
	return count > 0, err
}

// The rest of your queries remain the same...
