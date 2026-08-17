package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
)

// hash password pakai salt tetap dari username + sha256 berulang.
// cukup untuk aplikasi sederhana, bukan untuk produksi sensitif.
func hashPassword(username, password string) string {
	h := sha256.Sum256([]byte(username + ":" + password))
	for i := 0; i < 10000; i++ {
		h = sha256.Sum256(h[:])
	}
	return hex.EncodeToString(h[:])
}

func newToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func createUser(db *sql.DB, username, password string) error {
	_, err := db.Exec(`INSERT INTO users (username, password) VALUES (?, ?)`,
		username, hashPassword(username, password))
	return err
}

func checkLogin(db *sql.DB, username, password string) (int64, error) {
	var id int64
	var hash string
	err := db.QueryRow(`SELECT id, password FROM users WHERE username = ?`, username).Scan(&id, &hash)
	if err != nil {
		return 0, errors.New("user not found")
	}
	if hash != hashPassword(username, password) {
		return 0, errors.New("wrong password")
	}
	return id, nil
}

func createSession(db *sql.DB, userID int64) (string, error) {
	token := newToken()
	_, err := db.Exec(`INSERT INTO sessions (token, user_id) VALUES (?, ?)`, token, userID)
	return token, err
}

func userFromRequest(db *sql.DB, r *http.Request) (int64, error) {
	c, err := r.Cookie("session")
	if err != nil {
		return 0, errors.New("no session")
	}
	var userID int64
	err = db.QueryRow(`SELECT user_id FROM sessions WHERE token = ?`, c.Value).Scan(&userID)
	if err != nil {
		return 0, errors.New("invalid session")
	}
	return userID, nil
}

func setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
	})
}
