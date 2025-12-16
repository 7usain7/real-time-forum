package handlers

import (
	"encoding/json"
	"net/http"
	"real-time-forum/backend/database"
	"strconv"
	"strings"
)

func VoteHandler(w http.ResponseWriter, r *http.Request) {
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
		TargetType string `json:"target_type"`
		TargetID   int    `json:"target_id"`
		VoteType   int    `json:"vote_type"`
	}

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Invalid request format",
		})
		return
	}

	targetType := strings.ToLower(requestData.TargetType)
	if targetType != "post" && targetType != "comment" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Invalid target type",
		})
		return
	}

	if requestData.VoteType != 1 && requestData.VoteType != -1 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Invalid vote type",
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

	var existingVote int
	err = database.DB.QueryRow(`
		SELECT like_type FROM likes
		WHERE user_id = ? AND target_type = ? AND target_id = ?
	`, uid, targetType, requestData.TargetID).Scan(&existingVote)

	if err == nil {
		if existingVote == requestData.VoteType {
			_, err = database.DB.Exec(`
				DELETE FROM likes
				WHERE user_id = ? AND target_type = ? AND target_id = ?
			`, uid, targetType, requestData.TargetID)
		} else {
			_, err = database.DB.Exec(`
				UPDATE likes
				SET like_type = ?
				WHERE user_id = ? AND target_type = ? AND target_id = ?
			`, requestData.VoteType, uid, targetType, requestData.TargetID)
		}
	} else {
		_, err = database.DB.Exec(`
			INSERT INTO likes(user_id, target_type, target_id, like_type)
			VALUES (?, ?, ?, ?)
		`, uid, targetType, requestData.TargetID, requestData.VoteType)
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Failed to process vote",
		})
		return
	}

	var likeCount, dislikeCount int
	err = database.DB.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN like_type = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN like_type = -1 THEN 1 ELSE 0 END), 0)
		FROM likes
		WHERE target_type = ? AND target_id = ?
	`, targetType, requestData.TargetID).Scan(&likeCount, &dislikeCount)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Failed to get vote counts",
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"success":       true,
		"like_count":    likeCount,
		"dislike_count": dislikeCount,
	})
}

func GetVotesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	targetType := r.URL.Query().Get("target_type")
	targetIDStr := r.URL.Query().Get("target_id")

	if targetType == "" {
		targetType = "post"
	}

	if targetIDStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Target ID required",
		})
		return
	}

	targetID, err := strconv.Atoi(targetIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Invalid target ID",
		})
		return
	}

	var likeCount, dislikeCount int
	err = database.DB.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN like_type = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN like_type = -1 THEN 1 ELSE 0 END), 0)
		FROM likes
		WHERE target_type = ? AND target_id = ?
	`, targetType, targetID).Scan(&likeCount, &dislikeCount)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"error": "Failed to get vote counts",
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"like_count":    likeCount,
		"dislike_count": dislikeCount,
	})
}
