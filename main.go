package main

import (
	"log"
	"net/http"
)

func main() {
	db, err := openDB("data/notes.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	mux.HandleFunc("/register", registerHandler(db))
	mux.HandleFunc("/login", loginHandler(db))
	mux.HandleFunc("/logout", logoutHandler(db))

	mux.HandleFunc("/", indexHandler(db))
	mux.HandleFunc("POST /notes", createNoteHandler(db))
	mux.HandleFunc("GET /notes/{id}", noteHandler(db))
	mux.HandleFunc("POST /notes/{id}", noteHandler(db))
	mux.HandleFunc("DELETE /notes/{id}", deleteNoteHandler(db))

	mux.HandleFunc("GET /notes/{id}/share", shareHandler(db))
	mux.HandleFunc("POST /notes/{id}/share", shareHandler(db))
	mux.HandleFunc("POST /notes/{id}/unshare", unshareHandler(db))

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
