package handlers

import (
	"html/template"
	"net/http"
)

type ErrorHandler struct {
	tmpl *template.Template
}

func NewErrorHandler(tmpl *template.Template) *ErrorHandler {
	return &ErrorHandler{tmpl: tmpl}
}

func (h *ErrorHandler) NotFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	data := map[string]string{
		"Code":    "404",
		"Title":   "Страница не найдена",
		"Message": "Запрашиваемая страница не существует или была удалена.",
	}
	_ = h.tmpl.ExecuteTemplate(w, "error.html", data)
}

func (h *ErrorHandler) InternalError(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	data := map[string]string{
		"Code":    "500",
		"Title":   "Внутренняя ошибка сервера",
		"Message": "Что-то пошло не так на нашей стороне. Мы уже работаем над этим.",
	}
	_ = h.tmpl.ExecuteTemplate(w, "error.html", data)
}