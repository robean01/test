# Go example — Fieldnotes

A workshop catalogue using chi v5, the standard library's `html/template`, and embedded templates and CSS. Includes search, workshop details, a custom 404, and `GET /health` (JSON).

## Run

Requires Go 1.24 or newer. From this folder:

```sh
go mod download
go run .
```

Open http://localhost:8080. The server binds to all interfaces by default. Set `PORT=8081 go run .` to change the port, or `ADDR=127.0.0.1:8081 go run .` to restrict it to local access.

## Check and build

```sh
go test ./...
go vet ./...
go build -o fieldnotes .
./fieldnotes
```

Templates and CSS are embedded, so the binary can run from any directory. The catalogue is fixed source data in `main.go`; all request data is transient. There are no databases, persistent storage, sessions, cookies, or external services. Logs go to stderr.

Routes: `/`, `/workshops/{slug}`, `/health`, `/static/style.css`. Search uses `/?q=design`. Templates live in `templates/` and styling in `static/style.css`.

## Containers and buildpacks

The listener uses `ADDR` if set, otherwise `:$PORT`, otherwise `:8080`. In Kubernetes, leave `ADDR` unset and set `PORT` to match your Service's `targetPort` (for example `8080`). Kubernetes does not automatically set `PORT` from `containerPort`. Use `/health` for HTTP readiness and liveness probes.

The source root contains `go.mod` and a single main package, so a Go buildpack can detect and compile it. The buildpack must provide Go 1.24 or newer and access to download dependencies. All templates and assets are embedded in the binary; no extra runtime file-copy configuration is needed.

Exact builder support and launch-process selection must be checked against the buildpack provider. A buildpack image has not yet been built and tested.
