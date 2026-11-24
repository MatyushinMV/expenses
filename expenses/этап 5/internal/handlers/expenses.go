package handlers

import (
	"database/sql"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"expenses/internal/middleware"
	"expenses/internal/models"
	"expenses/internal/repository"
)

type ExpenseHandler struct {
	tmpl         *template.Template
	repo         *repository.ExpenseRepo
	categoryRepo *repository.CategoryRepo
}

func NewExpenseHandler(tmpl *template.Template, repo *repository.ExpenseRepo, categoryRepo *repository.CategoryRepo) *ExpenseHandler {
	return &ExpenseHandler{tmpl: tmpl, repo: repo, categoryRepo: categoryRepo}
}

func (h *ExpenseHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFrom(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	q := r.URL.Query()
	filter := repository.ExpenseFilter{UserID: userID}

	if id, err := strconv.Atoi(q.Get("category")); err == nil {
		filter.CategoryID = id
	}
	if from := q.Get("from"); from != "" {
		filter.From, _ = time.Parse("2006-01-02", from)
	}
	if to := q.Get("to"); to != "" {
		filter.To, _ = time.Parse("2006-01-02", to)
	}

	expenses, err := h.repo.GetAll(filter)
	if err != nil {
		http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	categories, err := h.categoryRepo.GetAll()
	if err != nil {
		http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"Expenses":   expenses,
		"Categories": categories,
		"Filter":     filter,
	}

	if err := h.tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		http.Error(w, "err: "+err.Error(), http.StatusInternalServerError)
	}
}

func (h *ExpenseHandler) NewForm(w http.ResponseWriter, r *http.Request) {
	categories, _ := h.categoryRepo.GetAll()
	data := map[string]any{
		"Expense":    models.Expense{Date: time.Now()},
		"Categories": categories,
		"IsEdit":     false,
	}

	if err := h.tmpl.ExecuteTemplate(w, "expense_form.html", data); err != nil {
		http.Error(w, "err: "+err.Error(), http.StatusInternalServerError)
	}
}

func (h *ExpenseHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFrom(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}

	amount, _ := strconv.ParseFloat(r.FormValue("amount"), 64)
	date, _ := time.Parse("2006-01-02", r.FormValue("date"))
	categoryID, _ := strconv.Atoi(r.FormValue("category_id"))

	_, err := h.repo.Create(models.Expense{
		Amount:      amount,
		Description: r.FormValue("description"),
		Date:        date,
		CategoryID:  categoryID,
		UserID:      userID,
	})
	if err != nil {
		http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *ExpenseHandler) EditForm(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFrom(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	exp, err := h.repo.GetByID(id, userID)
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	categories, _ := h.categoryRepo.GetAll()
	data := map[string]any{
		"Expense":    exp,
		"Categories": categories,
		"IsEdit":     true,
	}
	if err := h.tmpl.ExecuteTemplate(w, "expense_form.html", data); err != nil {
		http.Error(w, "err: "+err.Error(), http.StatusInternalServerError)
	}
}

func (h *ExpenseHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFrom(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}

	id, _ := strconv.Atoi(r.FormValue("id"))
	amount, _ := strconv.ParseFloat(r.FormValue("amount"), 64)
	date, _ := time.Parse("2006-01-02", r.FormValue("date"))
	categoryID, _ := strconv.Atoi(r.FormValue("category_id"))

	err := h.repo.Update(models.Expense{
		ID:          id,
		Amount:      amount,
		Description: r.FormValue("description"),
		Date:        date,
		CategoryID:  categoryID,
		UserID:      userID,
	})
	if err != nil {
		http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *ExpenseHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFrom(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	id, _ := strconv.Atoi(r.FormValue("id"))
	if err := h.repo.Delete(id, userID); err != nil {
		http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}