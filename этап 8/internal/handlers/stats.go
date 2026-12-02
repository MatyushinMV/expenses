package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"expenses/internal/middleware"
	"expenses/internal/repository"
)

type StatsHandler struct {
	repo *repository.ExpenseRepo
}

func NewStatsHandler(repo *repository.ExpenseRepo) *StatsHandler {
	return &StatsHandler{repo: repo}
}

func (h *StatsHandler) ByCategory(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFrom(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	q := r.URL.Query()
	var from, to time.Time
	if f := q.Get("from"); f != "" {
		from, _ = time.Parse("2006-01-02", f)
	}
	if t := q.Get("to"); t != "" {
		to, _ = time.Parse("2006-01-02", t)
	}

	stats, err := h.repo.GetStatsByCategory(userID, from, to)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (h *StatsHandler) ByMonth(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFrom(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	yearStr := r.URL.Query().Get("year")
	year := time.Now().Year()
	if y, err := strconv.Atoi(yearStr); err == nil && y > 2000 {
		year = y
	}

	stats, err := h.repo.GetStatsByMonth(userID, year)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}