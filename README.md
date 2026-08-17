# Notes App

A simple note-taking application built with Go,
featuring user authentication and note sharing between users.
Frontend uses HTMX, no separate JS build step required.

## Features

- User registration and login
- CRUD for notes (create, view, edit, delete)
- Share notes with other users with specific permissions
- Server-rendered HTML (Go templates) with HTMX for interactivity

## Tech Stack

- Go 1.26
- SQLite (`modernc.org/sqlite`, pure Go, no CGO required)
- HTMX for partial page updates
- Standard `net/http` (no framework)

## Project Structure

```
notes-app/
├── main.go              entrypoint, routing
├── auth.go               authentication logic & password hashing
├── db.go                  database connection & setup
├── handler_auth.go        register/login/logout handlers
├── handlers_notes.go       note CRUD handlers
├── handler_share.go       share/unshare handlers
├── render.go               template rendering helper
├── data/notes.db          SQLite database file
├── static/                 static assets (CSS, JS, HTMX)
└── templates/                HTML templates
```

## Running Locally

Make sure Go 1.26 or later is installed.

```bash
go mod download
go run .
```

The server will run on `http://localhost:8080`.

## Build

```bash
go build -o notes-app .
./notes-app
```

## Database

The schema is created automatically on startup via `db.go`.
