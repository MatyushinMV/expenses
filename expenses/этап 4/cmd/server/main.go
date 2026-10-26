package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"

	"expenses/internal/handlers"
	"expenses/internal/repository"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "expenses.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := repository.Migrate(db, "001_init", "migrations/001_init.sql"); err != nil {
		log.Fatal("migration 1 error: ", err)
	}
	if err := repository.Migrate(db, "002_categories", "migrations/002_categories.sql"); err != nil {
		log.Fatal("migration 2 error: ", err)
	}

	repo := repository.NewExpenseRepo(db)
	catRepo := repository.NewCategoryRepo(db)
	
	tmpl := template.Must(template.ParseGlob("web/templates/*.html"))
	h := handlers.NewExpenseHandler(tmpl, repo, catRepo)

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	})

	mux.HandleFunc("/expenses/new", h.NewForm)
	mux.HandleFunc("/expenses/edit", h.EditForm)
	mux.HandleFunc("/expenses/update", h.Update)
	mux.HandleFunc("/expenses/delete", h.Delete)

	mux.HandleFunc("/expenses", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.List(w, r)
		case http.MethodPost:
			h.Create(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	log.Println("server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}