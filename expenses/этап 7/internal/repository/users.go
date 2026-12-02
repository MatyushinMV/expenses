package repository

import (
	"database/sql"
	"time"

	"expenses/internal/models"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(email, passwordHash string) (int64, error) {
	res, err := r.db.Exec(
		`INSERT INTO users(email, password_hash) VALUES(?, ?)`,
		email, passwordHash,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *UserRepo) GetByEmail(email string) (models.User, error) {
	var u models.User
	var created string
	err := r.db.QueryRow(
		`SELECT id, email, password_hash, created_at FROM users WHERE email = ?`,
		email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &created)
	if err != nil {
		return u, err
	}
	u.CreatedAt, _ = parseDateTime(created)
	return u, nil
}

func (r *UserRepo) GetByID(id int) (models.User, error) {
	var u models.User
	var created string
	err := r.db.QueryRow(
		`SELECT id, email, password_hash, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &created)
	if err != nil {
		return u, err
	}
	u.CreatedAt, _ = parseDateTime(created)
	return u, nil
}

func (r *UserRepo) EmailExists(email string) (bool, error) {
	var n int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM users WHERE email = ?`, email).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func parseDateTime(s string) (time.Time, error) {
	layouts := []string{
		"2006-01-02 15:04:05",
		time.RFC3339,
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, sql.ErrNoRows
}