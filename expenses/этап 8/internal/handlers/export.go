package handlers

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"expenses/internal/middleware"
	"expenses/internal/repository"
)

type ExportHandler struct {
	repo *repository.ExpenseRepo
}

func NewExportHandler(repo *repository.ExpenseRepo) *ExportHandler {
	return &ExportHandler{repo: repo}
}

func (h *ExportHandler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFrom(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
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

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="expenses.csv"`)

	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	defer writer.Flush()

	_ = writer.Write([]string{"ID", "Дата", "Сумма", "Категория", "Описание"})

	for _, e := range expenses {
		row := []string{
			strconv.Itoa(e.ID),
			e.Date.Format("2006-01-02"),
			fmt.Sprintf("%.2f", e.Amount),
			e.CategoryName,
			e.Description,
		}
		_ = writer.Write(row)
	}
}