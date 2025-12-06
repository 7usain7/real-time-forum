package handlers

import (
	"html/template"
	"net/http"
	"real-time-forum/backend/config"
)

// renderPage renders different data based on the page
func renderPage(w http.ResponseWriter, r *http.Request, templateName string, data any) {
	file := "frontend/index.html"
	tpl, err := template.ParseFiles(file)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to parse template: "+err.Error())
		// Send minimal HTML as fallback
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Determine which page to show initially
	username := CurrentUsername(r)
	initialPage := "login"
	if username != "" {
		initialPage = "feed"
	}

	// Create page data with initial state
	pageData := struct {
		InitialPage string
		Username    string
		Data        any
	}{
		InitialPage: initialPage,
		Username:    username,
		Data:        data,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tpl.Execute(w, pageData); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to execute template: "+err.Error())
		http.Error(w, "Template Error", http.StatusInternalServerError)
	}
}
