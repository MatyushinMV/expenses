package middleware

import (
	"database/sql"
	"log"
	"net/http"

	"expenses/internal/auth"
	"expenses/internal/repository"
)

const SessionCookieName = "session_id"

func RequireAuth(sessionRepo *repository.SessionRepo, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		userID, err := sessionRepo.GetUserID(cookie.Value)
		if err == sql.ErrNoRows || err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ctx := auth.WithUserID(r.Context(), userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RequireAuthFunc(sessionRepo *repository.SessionRepo, next http.HandlerFunc) http.HandlerFunc {
	return RequireAuth(sessionRepo, next).ServeHTTP
}

func UserIDFrom(r *http.Request) (int, bool) {
	return auth.UserID(r.Context())
}

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("PANIC: %v", err)
				http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}