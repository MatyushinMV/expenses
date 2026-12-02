package repository

import (
	"database/sql"
	"time"
)

type SessionRepo struct {
	db *sql.DB
}

func NewSessionRepo(db *sql.DB) *SessionRepo {
	return &SessionRepo{db: db}
}

func (r *SessionRepo) Create(sessionID string, userID int, expiresAt time.Time) error {
	_, err := r.db.Exec(
		`INSERT INTO sessions(session_id, user_id, expires_at) VALUES(?, ?, ?)`,
		sessionID, userID, expiresAt.Format(time.RFC3339),
	)
	return err
}

func (r *SessionRepo) GetUserID(sessionID string) (int, error) {
	var userID int
	var expiresStr string
	err := r.db.QueryRow(
		`SELECT user_id, expires_at FROM sessions WHERE session_id = ?`,
		sessionID,
	).Scan(&userID, &expiresStr)
	if err != nil {
		return 0, err
	}
	expiresAt, err := time.Parse(time.RFC3339, expiresStr)
	if err != nil || time.Now().After(expiresAt) {
		return 0, sql.ErrNoRows
	}
	return userID, nil
}

func (r *SessionRepo) Delete(sessionID string) error {
	_, err := r.db.Exec(`DELETE FROM sessions WHERE session_id = ?`, sessionID)
	return err
}

func (r *SessionRepo) DeleteExpired() error {
	_, err := r.db.Exec(`DELETE FROM sessions WHERE expires_at < ?`, time.Now().Format(time.RFC3339))
	return err
}