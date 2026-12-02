package repository

import (
	"database/sql"
	"fmt"
	"time"

	"expenses/internal/models"
)

type ExpenseRepo struct {
	db *sql.DB
}

func NewExpenseRepo(db *sql.DB) *ExpenseRepo {
	return &ExpenseRepo{db: db}
}

type ExpenseFilter struct {
	UserID     int
	CategoryID int
	From, To   time.Time
}

func (r *ExpenseRepo) Create(e models.Expense) (int64, error) {
	res, err := r.db.Exec(
		`INSERT INTO expenses(amount, description, date, category_id, user_id) VALUES(?, ?, ?, ?, ?)`,
		e.Amount, e.Description, e.Date.Format("2006-01-02"), e.CategoryID, e.UserID,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ExpenseRepo) GetAll(f ExpenseFilter) ([]models.Expense, error) {
	query := `
		SELECT e.id, e.amount, e.description, e.date,
		       COALESCE(e.category_id, 0), COALESCE(c.name, 'Без категории'), COALESCE(e.user_id, 0)
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE e.user_id = ?`
	args := []any{f.UserID}

	if f.CategoryID > 0 {
		query += " AND e.category_id = ?"
		args = append(args, f.CategoryID)
	}
	if !f.From.IsZero() {
		query += " AND e.date >= ?"
		args = append(args, f.From.Format("2006-01-02"))
	}
	if !f.To.IsZero() {
		query += " AND e.date <= ?"
		args = append(args, f.To.Format("2006-01-02"))
	}

	query += " ORDER BY e.date DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Expense
	for rows.Next() {
		var e models.Expense
		var dateStr string
		if err := rows.Scan(&e.ID, &e.Amount, &e.Description, &dateStr, &e.CategoryID, &e.CategoryName, &e.UserID); err != nil {
			return nil, err
		}
		e.Date, _ = time.Parse("2006-01-02", dateStr)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *ExpenseRepo) GetByID(id, userID int) (models.Expense, error) {
	var e models.Expense
	var dateStr string
	err := r.db.QueryRow(
		`SELECT id, amount, description, date, COALESCE(category_id, 0), COALESCE(user_id, 0)
		 FROM expenses WHERE id = ? AND user_id = ?`, id, userID,
	).Scan(&e.ID, &e.Amount, &e.Description, &dateStr, &e.CategoryID, &e.UserID)
	if err != nil {
		return e, err
	}
	e.Date, _ = time.Parse("2006-01-02", dateStr)
	return e, nil
}

func (r *ExpenseRepo) Update(e models.Expense) error {
	_, err := r.db.Exec(
		`UPDATE expenses SET amount = ?, description = ?, date = ?, category_id = ?
		 WHERE id = ? AND user_id = ?`,
		e.Amount, e.Description, e.Date.Format("2006-01-02"), e.CategoryID, e.ID, e.UserID,
	)
	return err
}

func (r *ExpenseRepo) Delete(id, userID int) error {
	_, err := r.db.Exec(`DELETE FROM expenses WHERE id = ? AND user_id = ?`, id, userID)
	return err
}

// --- Статистика ---

type CategoryStat struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}

func (r *ExpenseRepo) GetStatsByCategory(userID int, from, to time.Time) ([]CategoryStat, error) {
	query := `
		SELECT COALESCE(c.name, 'Без категории') as name, SUM(e.amount) as total
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE e.user_id = ?`
	args := []any{userID}

	if !from.IsZero() {
		query += " AND e.date >= ?"
		args = append(args, from.Format("2006-01-02"))
	}
	if !to.IsZero() {
		query += " AND e.date <= ?"
		args = append(args, to.Format("2006-01-02"))
	}

	query += " GROUP BY e.category_id, c.name ORDER BY total DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CategoryStat
	for rows.Next() {
		var s CategoryStat
		if err := rows.Scan(&s.Name, &s.Amount); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

type MonthStat struct {
	Month  string  `json:"month"`
	Amount float64 `json:"amount"`
}

func (r *ExpenseRepo) GetStatsByMonth(userID int, year int) ([]MonthStat, error) {
	query := `
		SELECT strftime('%Y-%m', date) as month, SUM(amount) as total
		FROM expenses
		WHERE user_id = ? AND strftime('%Y', date) = ?
		GROUP BY month
		ORDER BY month ASC`
	rows, err := r.db.Query(query, userID, fmt.Sprintf("%d", year))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []MonthStat
	for rows.Next() {
		var s MonthStat
		if err := rows.Scan(&s.Month, &s.Amount); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}