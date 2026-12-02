package repository

import (
	"database/sql"
	"log"
	"os"
)

func Migrate(db *sql.DB, name string, path string) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY)`)
	if err != nil {
		return err
	}

	var exists int
	err = db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE name = ?`, name).Scan(&exists)
	if err != nil {
		return err
	}

	if exists > 0 {
		log.Printf("Миграция %s уже применена, пропускаем...", name)
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	_, err = db.Exec(string(data))
	if err != nil {
		return err
	}

	_, err = db.Exec(`INSERT INTO schema_migrations (name) VALUES (?)`, name)
	if err != nil {
		return err
	}

	log.Printf("Миграция %s успешно применена.", name)
	return nil
}