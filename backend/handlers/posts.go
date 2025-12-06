package handlers

import (
	"net/http"
	"real-time-forum/backend/config"
	"real-time-forum/backend/database"
	"real-time-forum/backend/models"
	"strings"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	// if r.Method == http.MethodPost {
	// 	handleCreatePost(w, r)
	// 	return
	// }

	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		renderPage(w, r, "error", config.NotFound)
		return
	}

	sessionID := getSessionID(r)
	if sessionID == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	posts, filter, err := fetchAndFilterPosts(r)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to fetch/filter posts: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	categories, err := models.FetchAllCategories()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to fetch categories: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	errorType := r.URL.Query().Get("error")
	errorType = errorString(errorType)

	// Get validation errors from temporary storage using the package functions
	var validationErrorList []string
	if sessionID != "" {
		validationErrorList = GetValidationErrors(sessionID)
	}

	data := prepareIndexData(posts, categories, filter, errorType, validationErrorList)

	renderPage(w, r, "index", data)
}

// handleCreatePost handles POST requests for creating posts
func handleCreatePost(w http.ResponseWriter, r *http.Request) {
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
