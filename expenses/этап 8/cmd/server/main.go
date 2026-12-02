package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"os"

	"expenses/internal/handlers"
	"expenses/internal/middleware"
	"expenses/internal/repository"

	"github.com/joho/godotenv"
	_ "modernc.org/sqlite"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Файл .env не найден, используем значения по умолчанию")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "expenses.db"
	}

	db, err := sql.Open("sqlite", dbPath)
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
	if err := repository.Migrate(db, "003_users", "migrations/003_users.sql"); err != nil {
		log.Fatal("migration 3 error: ", err)
	}

	repo := repository.NewExpenseRepo(db)
	catRepo := repository.NewCategoryRepo(db)
	userRepo := repository.NewUserRepo(db)
	sessionRepo := repository.NewSessionRepo(db)

	tmpl := template.Must(template.ParseGlob("web/templates/*.html"))

	h := handlers.NewExpenseHandler(tmpl, repo, catRepo)
	ah := handlers.NewAuthHandler(tmpl, userRepo, sessionRepo)
	sh := handlers.NewStatsHandler(repo)
	ph := handlers.NewPageHandler(tmpl)
	eh := handlers.NewErrorHandler(tmpl)
	exh := handlers.NewExportHandler(repo)
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			eh.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	})

	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			ah.LoginForm(w, r)
		case http.MethodPost:
			ah.Login(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			ah.RegisterForm(w, r)
		case http.MethodPost:
			ah.Register(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/logout", ah.Logout)

	mux.HandleFunc("/expenses", middleware.RequireAuthFunc(sessionRepo, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.List(w, r)
		case http.MethodPost:
			h.Create(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))

	mux.HandleFunc("/expenses/new", middleware.RequireAuthFunc(sessionRepo, h.NewForm))
	mux.HandleFunc("/expenses/edit", middleware.RequireAuthFunc(sessionRepo, h.EditForm))
	mux.HandleFunc("/expenses/update", middleware.RequireAuthFunc(sessionRepo, h.Update))
	mux.HandleFunc("/expenses/delete", middleware.RequireAuthFunc(sessionRepo, h.Delete))

	mux.HandleFunc("/expenses/export", middleware.RequireAuthFunc(sessionRepo, exh.ExportCSV))

	mux.HandleFunc("/stats", middleware.RequireAuthFunc(sessionRepo, ph.StatsPage))
	mux.HandleFunc("/api/stats/by-category", middleware.RequireAuthFunc(sessionRepo, sh.ByCategory))
	mux.HandleFunc("/api/stats/by-month", middleware.RequireAuthFunc(sessionRepo, sh.ByMonth))

	handlerWithMiddleware := middleware.Recover(middleware.Logger(mux))

	log.Println("server started on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, handlerWithMiddleware))
}