package main

import (
	"database/sql"
	"net/http"
)

func shareHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := userFromRequest(db, r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id := r.PathValue("id")

		// hanya owner yang boleh mengatur share
		var ownerID int64
		if err := db.QueryRow(`SELECT owner_id FROM notes WHERE id = ?`, id).Scan(&ownerID); err != nil {
			http.NotFound(w, r)
			return
		}
		if ownerID != userID {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		if r.Method == http.MethodPost {
			username := r.FormValue("username")
			permission := r.FormValue("permission")
			if permission != "edit" {
				permission = "view"
			}
			var targetID int64
			if err := db.QueryRow(`SELECT id FROM users WHERE username = ?`, username).Scan(&targetID); err != nil {
				http.Redirect(w, r, "/notes/"+id+"/share?error=user+tidak+ditemukan", http.StatusSeeOther)
				return
			}
			db.Exec(`INSERT INTO note_shares (note_id, user_id, permission) VALUES (?, ?, ?)
				ON CONFLICT(note_id, user_id) DO UPDATE SET permission = excluded.permission`,
				id, targetID, permission)
			http.Redirect(w, r, "/notes/"+id+"/share", http.StatusSeeOther)
			return
		}

		rows, err := db.Query(`
			SELECT u.username, s.permission FROM note_shares s
			JOIN users u ON u.id = s.user_id
			WHERE s.note_id = ?`, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type shared struct{ Username, Permission string }
		var list []shared
		for rows.Next() {
			var s shared
			rows.Scan(&s.Username, &s.Permission)
			list = append(list, s)
		}

		renderTemplate(w, "share.html", map[string]any{
			"NoteID": id,
			"Shares": list,
			"Error":  r.URL.Query().Get("error"),
		})
	}
}

func unshareHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := userFromRequest(db, r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id := r.PathValue("id")
		var ownerID int64
		if err := db.QueryRow(`SELECT owner_id FROM notes WHERE id = ?`, id).Scan(&ownerID); err != nil || ownerID != userID {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		db.Exec(`DELETE FROM note_shares WHERE note_id = ? AND user_id = (SELECT id FROM users WHERE username = ?)`,
			id, r.FormValue("username"))
		http.Redirect(w, r, "/notes/"+id+"/share", http.StatusSeeOther)
	}
}
