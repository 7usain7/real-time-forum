package handlers

import (
	"encoding/json"
	"net/http"
	"real-time-forum/backend/config"
	"real-time-forum/backend/database"
	"strings"
	"time"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	// if r.Method == http.MethodPost {
	// 	handleCreatePost(w, r)
	// 	return
	// }

	// if r.URL.Path != "/" {
	// 	w.WriteHeader(http.StatusNotFound)
	// 	renderPage(w, r, "error", config.NotFound)
	// 	return
	// }

	// posts, filter, err := fetchAndFilterPosts(r)
	// if err != nil {
	// 	w.WriteHeader(http.StatusInternalServerError)
	// 	config.WriteErrorLog("error.log", "failed to fetch/filter posts: "+err.Error())
	// 	renderPage(w, r, "error", config.InternalServerError)
	// 	return
	// }
	validSPARoutes := map[string]bool{
		"/":         true,
		"/home":     true,
		"/login":    true,
		"/register": true,
		"/chat":     true,
		"/profile":  true,
	}

	if validSPARoutes[r.URL.Path] {
		http.ServeFile(w, r, "frontend/index.html")
		return
	}

	w.WriteHeader(http.StatusNotFound)
	renderPage(w, r, "error", config.NotFound)
}

// handleCreatePost handles POST requests for creating posts
func HandleCreatePost(w http.ResponseWriter, r *http.Request) {
	username := CurrentUsername(r)
	if username == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Parse form to get all form data
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		config.WriteErrorLog("error.log", "failed to parse form: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	body := strings.TrimSpace(r.FormValue("body"))
	categories := r.Form["categories"]

	// Validation with specific error types
	var validationErrorList []string

	// Check required fields
	if title == "" {
		validationErrorList = append(validationErrorList, "title_required")
	} else if len(title) > 128 {
		validationErrorList = append(validationErrorList, "title_too_long")
	}

	if body == "" {
		validationErrorList = append(validationErrorList, "body_required")
	} else if len(body) > 512 {
		validationErrorList = append(validationErrorList, "body_too_long")
	}

	if len(categories) == 0 {
		validationErrorList = append(validationErrorList, "categories_required")
	}

	if len(validationErrorList) > 0 {
		// Store validation errors temporarily using session ID as key
		sessionID := getSessionID(r)
		if sessionID != "" {
			SetValidationErrors(sessionID, validationErrorList)
		}
		http.Redirect(w, r, "/#new-post", http.StatusSeeOther)
		return
	}

	uid, _, _, _, _, err := database.GetUserByUsername(username)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to get user ID: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	// Get the post ID after insertion
	res, err := database.DB.Exec(
		`INSERT INTO posts(user_id, title, body) VALUES (?, ?, ?)`,
		uid, title, body,
	)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to create post: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	// Handle categories
	RawPostID, err := res.LastInsertId()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to get post ID: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}
	postID := int(RawPostID)

	for _, categorieName := range categories {
		var categorieID int

		err := database.DB.QueryRow("SELECT id FROM categories WHERE name = ?", categorieName).Scan(&categorieID)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			config.WriteErrorLog("error.log", "failed to query category: "+err.Error())
			return
		}
		// Link post to category
		_, err = database.DB.Exec("INSERT OR IGNORE INTO post_categories(post_id, category_id) VALUES (?, ?)", postID, categorieID)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			config.WriteErrorLog("error.log", "failed to link category: "+err.Error())
			return
		}
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func GetPostsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Check authentication
	username := CurrentUsername(r)
	if username == "" {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{
			"errors": []string{"Unauthorized"},
		})
		return
	}

	// Fetch all posts
	rows, err := database.DB.Query(`
		SELECT p.id, p.title, p.body, p.created_at, u.username
		FROM posts p
		JOIN users u ON p.user_id = u.id
		ORDER BY p.created_at DESC
	`)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"errors": []string{"Failed to fetch posts"},
		})
		return
	}
	defer rows.Close()

	type Post struct {
		ID        int       `json:"id"`
		Title     string    `json:"title"`
		Content   string    `json:"content"`
		Author    string    `json:"author"`
		CreatedAt time.Time `json:"created_at"`
	}

	var posts []Post
	for rows.Next() {
		var post Post
		if err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.Author); err != nil {
			continue
		}
		posts = append(posts, post)
	}

	if posts == nil {
		posts = []Post{}
	}

	json.NewEncoder(w).Encode(posts)
}

// create new posts in JSON
func CreatedPostsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Check authentication
	username := CurrentUsername(r)
	if username == "" {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{
			"errors": []string{"Unauthorized"},
		})
		return
	}

	// Parse JSON request
	var requestData struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"errors": []string{"Invalid request format"},
		})
		return
	}

	title := strings.TrimSpace(requestData.Title)
	content := strings.TrimSpace(requestData.Content)

	// Validation
	var validationErrors []string

	if title == "" {
		validationErrors = append(validationErrors, "Title is required")
	} else if len(title) > 128 {
		validationErrors = append(validationErrors, "Title is too long (max 128 characters)")
	}

	if content == "" {
		validationErrors = append(validationErrors, "Content is required")
	} else if len(content) > 512 {
		validationErrors = append(validationErrors, "Content is too long (max 512 characters)")
	}

	if len(validationErrors) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"errors": validationErrors,
		})
		return
	}

	// Get user ID
	uid, _, _, _, _, err := database.GetUserByUsername(username)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"errors": []string{"Failed to get user information"},
		})
		return
	}

	// Create post
	_, err = database.DB.Exec(
		`INSERT INTO posts(user_id, title, body) VALUES (?, ?, ?)`,
		uid, title, content,
	)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"errors": []string{"Failed to create post"},
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"message": "Post created successfully",
	})
}
