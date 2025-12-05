package handlers

import (
	"html/template"
	"net/http"
	"real-time-forum/backend/config"
)

// renderPage renders a template with common data
func renderPage(w http.ResponseWriter, r *http.Request, templateName string, data any) {
	file := "web/templates/" + templateName + ".html"
	tpl, err := template.ParseFiles(file)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		config.WriteErrorLog("error.log", "failed to parse template: "+err.Error())
		renderPage(w, r, "error", config.InternalServerError)
		return
	}

	// Create base data structure
	pageData := struct {
		Username string
		Data     any
	}{
		Username: CurrentUsername(r),
		Data:     data,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tpl.Execute(w, pageData); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		renderPage(w, r, "Can't Access Template", config.InternalServerError)
		return
	}
}
