package database

import (
	"database/sql"
	"time"
)

// User Queries
func GetUserByID(id int) (*sql.Row, error) {
	row := DB.QueryRow(`SELECT id, email, username, created_at FROM users WHERE id = ?`, id)
	return row, nil
}

func GetUserByEmail(email string) (*sql.Row, error) {
	row := DB.QueryRow(`SELECT id, email, username, password_hash, created_at FROM users WHERE email = ?`, email)
	return row, nil
}

func GetUserByUsername(username string) (*sql.Row, error) {
	row := DB.QueryRow(`SELECT id, email, username, password_hash, created_at FROM users WHERE username = ?`, username)
	return row, nil
}

func CreateUser(email, username, passwordHash string) (int, error) {
	result, err := DB.Exec(
		`INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)`,
		email, username, passwordHash,
	)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	return int(id), err
}

// Session Queries
func CreateSession(sessionID string, userID int, expiresAt time.Time) error {
	_, err := DB.Exec(
		`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`,
		sessionID, userID, expiresAt,
	)
	return err
}

func GetSession(sessionID string) (*sql.Row, error) {
	row := DB.QueryRow(`
		SELECT s.id, s.user_id, s.expires_at, u.username 
		FROM sessions s 
		JOIN users u ON s.user_id = u.id 
		WHERE s.id = ? AND s.expires_at > CURRENT_TIMESTAMP`,
		sessionID,
	)
	return row, nil
}

func DeleteSession(sessionID string) error {
	_, err := DB.Exec(`DELETE FROM sessions WHERE id = ?`, sessionID)
	return err
}

func DeleteUserSessions(userID int) error {
	_, err := DB.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

// Post Queries
func CreatePost(userID int, title, body string) (int, error) {
	result, err := DB.Exec(
		`INSERT INTO posts (user_id, title, body) VALUES (?, ?, ?)`,
		userID, title, body,
	)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	return int(id), err
}

func GetPostByID(id int) (*sql.Row, error) {
	row := DB.QueryRow(`
		SELECT p.id, p.user_id, p.title, p.body, p.created_at, u.username 
		FROM posts p 
		JOIN users u ON p.user_id = u.id 
		WHERE p.id = ?`,
		id,
	)
	return row, nil
}

func GetAllPosts() (*sql.Rows, error) {
	rows, err := DB.Query(`
		SELECT p.id, p.user_id, p.title, p.body, p.created_at, u.username 
		FROM posts p 
		JOIN users u ON p.user_id = u.id 
		ORDER BY p.created_at DESC`,
	)
	return rows, err
}

func GetPostsByUser(userID int) (*sql.Rows, error) {
	rows, err := DB.Query(`
		SELECT p.id, p.user_id, p.title, p.body, p.created_at, u.username 
		FROM posts p 
		JOIN users u ON p.user_id = u.id 
		WHERE p.user_id = ? 
		ORDER BY p.created_at DESC`,
		userID,
	)
	return rows, err
}

func DeletePost(postID int) error {
	_, err := DB.Exec(`DELETE FROM posts WHERE id = ?`, postID)
	return err
}

// Category Queries
func GetAllCategories() (*sql.Rows, error) {
	return DB.Query(`SELECT id, name FROM categories ORDER BY name`)
}

func CreateCategory(name string) error {
	_, err := DB.Exec(`INSERT INTO categories (name) VALUES (?)`, name)
	return err
}

func AddCategoryToPost(postID, categoryID int) error {
	_, err := DB.Exec(
		`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`,
		postID, categoryID,
	)
	return err
}

func GetPostCategories(postID int) (*sql.Rows, error) {
	return DB.Query(`
		SELECT c.id, c.name 
		FROM categories c 
		JOIN post_categories pc ON c.id = pc.category_id 
		WHERE pc.post_id = ?`,
		postID,
	)
}

// Comment Queries
func CreateComment(postID, userID int, body string) (int, error) {
	result, err := DB.Exec(
		`INSERT INTO comments (post_id, user_id, body) VALUES (?, ?, ?)`,
		postID, userID, body,
	)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	return int(id), err
}

func GetCommentsByPost(postID int) (*sql.Rows, error) {
	rows, err := DB.Query(`
		SELECT c.id, c.post_id, c.user_id, c.body, c.created_at, u.username 
		FROM comments c 
		JOIN users u ON c.user_id = u.id 
		WHERE c.post_id = ? 
		ORDER BY c.created_at ASC`,
		postID,
	)
	return rows, err
}

func GetCommentByID(id int) (*sql.Row, error) {
	row := DB.QueryRow(`
		SELECT c.id, c.post_id, c.user_id, c.body, c.created_at, u.username 
		FROM comments c 
		JOIN users u ON c.user_id = u.id 
		WHERE c.id = ?`,
		id,
	)
	return row, nil
}

func DeleteComment(commentID int) error {
	_, err := DB.Exec(`DELETE FROM comments WHERE id = ?`, commentID)
	return err
}

// Like Queries
func AddLike(userID int, targetType string, targetID int, likeType int) error {
	_, err := DB.Exec(`
		INSERT INTO likes (user_id, target_type, target_id, like_type) 
		VALUES (?, ?, ?, ?) 
		ON CONFLICT(user_id, target_type, target_id) 
		DO UPDATE SET like_type = excluded.like_type`,
		userID, targetType, targetID, likeType,
	)
	return err
}

func RemoveLike(userID int, targetType string, targetID int) error {
	_, err := DB.Exec(
		`DELETE FROM likes WHERE user_id = ? AND target_type = ? AND target_id = ?`,
		userID, targetType, targetID,
	)
	return err
}

func GetLikesCount(targetType string, targetID int) (int, int, error) {
	var likes, dislikes int

	row := DB.QueryRow(`
		SELECT 
			COUNT(CASE WHEN like_type = 1 THEN 1 END) as likes,
			COUNT(CASE WHEN like_type = -1 THEN 1 END) as dislikes
		FROM likes 
		WHERE target_type = ? AND target_id = ?`,
		targetType, targetID,
	)

	err := row.Scan(&likes, &dislikes)
	return likes, dislikes, err
}

func GetUserLike(userID int, targetType string, targetID int) (*sql.Row, error) {
	row := DB.QueryRow(`
		SELECT like_type 
		FROM likes 
		WHERE user_id = ? AND target_type = ? AND target_id = ?`,
		userID, targetType, targetID,
	)
	return row, nil
}
