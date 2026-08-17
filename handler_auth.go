package main

import (
	"database/sql"
	"net/http"
)

func registerHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			renderTemplate(w, "register.html", nil)
			return
		}
		username := r.FormValue("username")
		password := r.FormValue("password")
		if err := createUser(db, username, password); err != nil {
			renderTemplate(w, "register.html", map[string]string{"Error": "username sudah dipakai"})
			return
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func loginHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			renderTemplate(w, "login.html", nil)
			return
		}
		username := r.FormValue("username")
		password := r.FormValue("password")
		userID, err := checkLogin(db, username, password)
		if err != nil {
			renderTemplate(w, "login.html", map[string]string{"Error": "username atau password salah"})
			return
		}
		token, err := createSession(db, userID)
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		setSessionCookie(w, token)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func logoutHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("session"); err == nil {
			db.Exec(`DELETE FROM sessions WHERE token = ?`, c.Value)
		}
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1})
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}
