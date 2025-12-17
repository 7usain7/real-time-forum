package handlers

import (
	"html/template"
	"net/http"
	"real-time-forum/backend/config"
)

// renderPage renders different data based on the page
func renderPage(w http.ResponseWriter, data ...int) {
	file := "frontend/index.html"
	statusCode := http.StatusOK
	if len(data) > 0 {
		statusCode = data[0]
	}

	tpl, err := template.ParseFiles(file)
	if err != nil {
		config.WriteErrorLog("error.log", "failed to parse template: "+err.Error())
		http.Error(w, "HTML parsing error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)

	if err := tpl.Execute(w, nil); err != nil {
		config.WriteErrorLog("error.log", "failed to execute template: "+err.Error())
	}
}
