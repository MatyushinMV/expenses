package repository

import (
	"database/sql"
	"time"

	"expenses/internal/models"
)

type ExpenseRepo struct {
	db *sql.DB
}

func NewExpenseRepo(db *sql.DB) *ExpenseRepo {
	return &ExpenseRepo{db: db}
}

func (r *ExpenseRepo) Create(e models.Expense) (int64, error) {
	res, err := r.db.Exec(
		`INSERT INTO expenses(amount, description, date) VALUES(?, ?, ?)`,
		e.Amount, e.Description, e.Date.Format("2006-01-02"),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ExpenseRepo) GetAll() ([]models.Expense, error) {
	rows, err := r.db.Query(
		`SELECT id, amount, description, date FROM expenses ORDER BY date DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Expense
	for rows.Next() {
		var e models.Expense
		var dateStr string
		if err := rows.Scan(&e.ID, &e.Amount, &e.Description, &dateStr); err != nil {
			return nil, err
		}
		e.Date, _ = time.Parse("2006-01-02", dateStr)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *ExpenseRepo) GetByID(id int) (models.Expense, error) {
	var e models.Expense
	var dateStr string
	err := r.db.QueryRow(
		`SELECT id, amount, description, date FROM expenses WHERE id = ?`, id,
	).Scan(&e.ID, &e.Amount, &e.Description, &dateStr)
	if err != nil {
		return e, err
	}
	e.Date, _ = time.Parse("2006-01-02", dateStr)
	return e, nil
}

func (r *ExpenseRepo) Update(e models.Expense) error {
	_, err := r.db.Exec(
		`UPDATE expenses SET amount = ?, description = ?, date = ? WHERE id = ?`,
		e.Amount, e.Description, e.Date.Format("2006-01-02"), e.ID,
	)
	return err
}

func (r *ExpenseRepo) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM expenses WHERE id = ?`, id)
	return err
}