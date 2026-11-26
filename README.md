# Go example — Fieldnotes

A workshop catalogue using chi v5, the standard library's `html/template`, and embedded templates and CSS. Includes search, workshop details, a custom 404, and `GET /health` (JSON).

## Run

Requires Go 1.24 or newer. From this folder:

```sh
go mod download
go run .
```

Open http://localhost:8080. Set `ADDR=127.0.0.1:8081 go run .` to change the address.

## Check and build

```sh
go test ./...
go vet ./...
go build -o fieldnotes .
./fieldnotes
```

Templates and CSS are embedded, so the binary can run from any directory. The catalogue is fixed source data in `main.go`; all request data is transient. There are no databases, persistent storage, sessions, cookies, or external services. Logs go to stderr.

Routes: `/`, `/workshops/{slug}`, `/health`, `/static/style.css`. Search uses `/?q=design`. Templates live in `templates/` and styling in `static/style.css`.
