package handlers

import (
	"encoding/json"
	"net/http"
	"real-time-forum/backend/database"
	"strconv"
	"strings"
)

func GetCommentsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	postIDStr := r.URL.Query().Get("post_id")
	if postIDStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Post ID required",
		})
		return
	}

	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Invalid post ID",
		})
		return
	}

	type Comment struct {
		ID           int    `json:"id"`
		PostID       int    `json:"post_id"`
		UserID       int    `json:"user_id"`
		Username     string `json:"username"`
		Body         string `json:"body"`
		CreatedAt    string `json:"created_at"`
		LikeCount    int    `json:"like_count"`
		DislikeCount int    `json:"dislike_count"`
	}

	rows, err := database.DB.Query(`
		SELECT
			c.id,
			c.post_id,
			c.user_id,
			u.username,
			c.body,
			c.created_at,
			COALESCE((SELECT SUM(CASE WHEN like_type = 1 THEN 1 ELSE 0 END)
				FROM likes
				WHERE target_type = 'comment' AND target_id = c.id), 0) as like_count,
			COALESCE((SELECT SUM(CASE WHEN like_type = -1 THEN 1 ELSE 0 END)
				FROM likes
				WHERE target_type = 'comment' AND target_id = c.id), 0) as dislike_count
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC
	`, postID)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Failed to fetch comments",
		})
		return
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var comment Comment
		if err := rows.Scan(&comment.ID, &comment.PostID, &comment.UserID, &comment.Username,
			&comment.Body, &comment.CreatedAt, &comment.LikeCount, &comment.DislikeCount); err != nil {
			continue
		}
		comments = append(comments, comment)
	}

	if comments == nil {
		comments = []Comment{}
	}

	json.NewEncoder(w).Encode(comments)
}

func CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	username := CurrentUsername(r)
	if username == "" {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Unauthorized",
		})
		return
	}

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Method not allowed",
		})
		return
	}

	var requestData struct {
		PostID int    `json:"post_id"`
		Body   string `json:"body"`
	}

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Invalid request format",
		})
		return
	}

	body := strings.TrimSpace(requestData.Body)
	if body == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Comment body is required",
		})
		return
	}

	if len(body) > 500 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Comment is too long (max 500 characters)",
		})
		return
	}

	uid, _, _, _, _, err := database.GetUserByUsername(username)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Failed to get user information",
		})
		return
	}

	result, err := database.DB.Exec(`
		INSERT INTO comments(post_id, user_id, body)
		VALUES (?, ?, ?)
	`, requestData.PostID, uid, body)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Failed to create comment",
		})
		return
	}

	commentID, _ := result.LastInsertId()

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"success":    true,
		"message":    "Comment created successfully",
		"comment_id": commentID,
	})
}

func GetCommentCountHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	postIDStr := r.URL.Query().Get("post_id")
	if postIDStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Post ID required",
		})
		return
	}

	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Invalid post ID",
		})
		return
	}

	var count int
	err = database.DB.QueryRow(`
		SELECT COUNT(*) FROM comments WHERE post_id = ?
	`, postID).Scan(&count)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Failed to get comment count",
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"count": count,
	})
}
