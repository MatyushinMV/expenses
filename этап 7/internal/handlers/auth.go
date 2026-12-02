package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"html/template"
	"net/http"
	"strings"
	"time"

	"expenses/internal/middleware"
	"expenses/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	tmpl        *template.Template
	userRepo    *repository.UserRepo
	sessionRepo *repository.SessionRepo
}

func NewAuthHandler(tmpl *template.Template, userRepo *repository.UserRepo, sessionRepo *repository.SessionRepo) *AuthHandler {
	return &AuthHandler{tmpl: tmpl, userRepo: userRepo, sessionRepo: sessionRepo}
}

func (h *AuthHandler) RegisterForm(w http.ResponseWriter, r *http.Request) {
	data := map[string]any{"Error": "", "Email": ""}
	if err := h.tmpl.ExecuteTemplate(w, "register.html", data); err != nil {
		http.Error(w, "err: "+err.Error(), http.StatusInternalServerError)
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	email := strings.TrimSpace(strings.ToLower(r.FormValue("email")))
	password := r.FormValue("password")

	renderErr := func(msg string) {
		data := map[string]any{"Error": msg, "Email": email}
		_ = h.tmpl.ExecuteTemplate(w, "register.html", data)
	}

	if email == "" || !strings.Contains(email, "@") {
		w.WriteHeader(http.StatusBadRequest)
		renderErr("Введите корректный email")
		return
	}
	if len(password) < 6 {
		w.WriteHeader(http.StatusBadRequest)
		renderErr("Пароль должен быть не короче 6 символов")
		return
	}

	exists, err := h.userRepo.EmailExists(email)
	if err != nil {
		http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if exists {
		w.WriteHeader(http.StatusBadRequest)
		renderErr("Пользователь с таким email уже существует")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "hash error", http.StatusInternalServerError)
		return
	}
	if _, err := h.userRepo.Create(email, string(hash)); err != nil {
		http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *AuthHandler) LoginForm(w http.ResponseWriter, r *http.Request) {
	data := map[string]any{"Error": "", "Email": ""}
	if err := h.tmpl.ExecuteTemplate(w, "login.html", data); err != nil {
		http.Error(w, "err: "+err.Error(), http.StatusInternalServerError)
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	email := strings.TrimSpace(strings.ToLower(r.FormValue("email")))
	password := r.FormValue("password")

	renderErr := func(msg string) {
		data := map[string]any{"Error": msg, "Email": email}
		_ = h.tmpl.ExecuteTemplate(w, "login.html", data)
	}

	user, err := h.userRepo.GetByEmail(email)
	if err == sql.ErrNoRows {
		w.WriteHeader(http.StatusUnauthorized)
		renderErr("Неверный email или пароль")
		return
	}
	if err != nil {
		http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		renderErr("Неверный email или пароль")
		return
	}

	sessionID, err := newSessionID()
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}
	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	if err := h.sessionRepo.Create(sessionID, user.ID, expiresAt); err != nil {
		http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    sessionID,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(middleware.SessionCookieName); err == nil {
		_ = h.sessionRepo.Delete(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func newSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}