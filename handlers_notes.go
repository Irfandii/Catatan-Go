package main

import (
	"database/sql"
	"net/http"
	"strconv"
)

type Note struct {
	ID         int64
	Title      string
	Content    string
	Owner      bool
	Permission string
}

// daftar note yang dimiliki atau dishare ke user
func listNotes(db *sql.DB, userID int64) ([]Note, error) {
	rows, err := db.Query(`
		SELECT id, title, '', true, 'edit' FROM notes WHERE owner_id = ?
		UNION ALL
		SELECT n.id, n.title, '', false, s.permission
		FROM notes n JOIN note_shares s ON s.note_id = n.id
		WHERE s.user_id = ?
		ORDER BY id DESC`, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.Owner, &n.Permission); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, nil
}

// cek akses user ke sebuah note, return permission ("edit"/"view") atau error jika tidak ada akses
func notePermission(db *sql.DB, userID, noteID int64) (string, error) {
	var ownerID int64
	err := db.QueryRow(`SELECT owner_id FROM notes WHERE id = ?`, noteID).Scan(&ownerID)
	if err != nil {
		return "", err
	}
	if ownerID == userID {
		return "edit", nil
	}
	var perm string
	err = db.QueryRow(`SELECT permission FROM note_shares WHERE note_id = ? AND user_id = ?`,
		noteID, userID).Scan(&perm)
	if err != nil {
		return "", err
	}
	return perm, nil
}

func indexHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := userFromRequest(db, r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		notes, err := listNotes(db, userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		renderTemplate(w, "index.html", map[string]any{"Notes": notes})
	}
}

func createNoteHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := userFromRequest(db, r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		res, err := db.Exec(`INSERT INTO notes (owner_id, title, content) VALUES (?, '', '')`, userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		id, _ := res.LastInsertId()
		http.Redirect(w, r, "/notes/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
	}
}

func noteHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := userFromRequest(db, r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		perm, err := notePermission(db, userID, id)
		if err != nil {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		if r.Method == http.MethodPost {
			if perm != "edit" {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			_, err := db.Exec(`UPDATE notes SET title = ?, content = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
				r.FormValue("title"), r.FormValue("content"), id)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, "/notes/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
			return
		}

		var n Note
		err = db.QueryRow(`SELECT id, title, content FROM notes WHERE id = ?`, id).
			Scan(&n.ID, &n.Title, &n.Content)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		n.Permission = perm

		notes, err := listNotes(db, userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		renderTemplate(w, "note.html", map[string]any{"Note": n, "Notes": notes})
	}
}

func deleteNoteHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := userFromRequest(db, r)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		// hanya owner yang boleh hapus
		db.Exec(`DELETE FROM notes WHERE id = ? AND owner_id = ?`, id, userID)
		db.Exec(`DELETE FROM note_shares WHERE note_id = ?`, id)
		w.Header().Set("HX-Redirect", "/")
	}
}
