package handlers

import (
	"html/template"
	"net/http"
	"time"
)

type PageHandler struct {
	tmpl *template.Template
}

func NewPageHandler(tmpl *template.Template) *PageHandler {
	return &PageHandler{tmpl: tmpl}
}

func (h *PageHandler) StatsPage(w http.ResponseWriter, r *http.Request) {
	data := map[string]any{
		"Year": time.Now().Year(),
	}
	if err := h.tmpl.ExecuteTemplate(w, "stats.html", data); err != nil {
		http.Error(w, "err: "+err.Error(), http.StatusInternalServerError)
	}
}