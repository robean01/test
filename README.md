# Go example — Fieldnotes

A MySQL-backed workshop catalogue using chi v5, `database/sql`, go-sql-driver/mysql, and `html/template`. Includes search, workshop details, a custom 404, and a JSON liveness endpoint at `/health`. Templates and CSS are embedded in the binary.

## Run

Requires Go 1.25 or newer. Import the SQL below, then export the database environment variables before starting:

```sh
go mod download
go run .
```

Open http://localhost:8080. Go reads the process environment; it does not automatically load `.env`. `.env.example` documents variable names only.

The listener uses `ADDR` if set, otherwise `:$PORT`, otherwise `:8080`. In Kubernetes leave `ADDR` unset, and match the Service's `targetPort` to `PORT`. The server listens on all interfaces by default. Set `ADDR=127.0.0.1:8080` for local-only access.

## Database setup

Run `database/catalogue.sql` in the existing MySQL database named by `DB_DATABASE`, using your SQL console or the MySQL client. It creates `workshops` and inserts the three example workshops. It can be re-run without duplicating rows or overwriting existing edits. No database/user creation privileges are required; the initial import needs CREATE, INSERT, SELECT, and UPDATE permissions. The running apps only read the table and need SELECT.

From this folder, if the connection variables and CA file are available in your shell:

```sh
mysql --host="$DB_HOST" --port="${DB_PORT:-3306}" \
  --user="$DB_USERNAME" --password \
  --ssl-mode=VERIFY_IDENTITY \
  --ssl-ca="${DB_SSL_CA_FILE:-$MYSQL_ATTR_SSL_CA}" \
  "$DB_DATABASE" < database/catalogue.sql
```

The MySQL client prompts for the supplied database password. Use a MySQL client that supports `--ssl-mode=VERIFY_IDENTITY`. If importing through a SQL console, select the provisioned database and paste the contents of the SQL file instead.

Both examples use identical table definitions and seed data. If they share one database, import once. If each app has its own database, import into each. No migration or seed runs automatically at build or startup.

## Runtime database environment

The platform supplies these values; do not hardcode credentials or copy the local `.env` into an image.

| Variable | Purpose |
| --- | --- |
| `DB_CONNECTION` | `mysql` |
| `DB_HOST`, `DB_PORT` | Server hostname and port (port defaults to 3306) |
| `DB_DATABASE` | Existing database name |
| `DB_USERNAME`, `DB_PASSWORD` | Account credentials |
| `DATABASE_URL` | Optional `mysql://user:password@host:port/database`; takes precedence over individual connection fields when set. URL-encode special characters in credentials. |
| `DB_SSL_CA_FILE` | Preferred mounted CA certificate path, e.g. `/run/outfront-database/ca.crt` |
| `MYSQL_ATTR_SSL_CA` | Alias used when `DB_SSL_CA_FILE` is unset |
| `DB_SSL_CA` | PEM certificate text, used when neither file variable is set |

CA file settings take precedence over PEM text. An unreadable/invalid configured file fails rather than silently falling back. Both apps require TLS, verify the server certificate against the supplied CA, and verify that the server hostname matches its certificate. Use the provisioned hostname; an arbitrary IP or alias may not match the certificate. No insecure verification bypass is offered.

Catalogue queries are made on each request, with bound parameters and stable ordering (`sort_order`, then `slug`). There is no hardcoded fallback. Empty tables show an empty catalogue; query failures return HTTP 503. `/health` is a process liveness endpoint and does not query MySQL; a successful catalogue request verifies database/table availability.

## Check and build

```sh
go test ./...
go vet ./...
go build -o fieldnotes .
```

Unit tests do not require a database. To run the integration test, point the database environment variables at a **disposable test database** seeded from the SQL script, then run:

```sh
MYSQL_TEST_DATABASE=1 TEST_GOOD_CA_FILE="$DB_SSL_CA_FILE" \
  TEST_WRONG_HOST="<alias-that-does-not-match-the-certificate>" \
  go test -run TestMySQLIntegration -v
```

The integration test creates and removes a temporary workshop row. It also checks CA rejection and hostname verification: set `TEST_GOOD_CA_FILE` to the valid mounted CA path, and `TEST_WRONG_HOST` to a DNS alias/IP that reaches the same server but does not match its certificate.

## Buildpacks

Build from this folder using a Go buildpack with Go 1.25+ support. Dependency downloads are needed during build, but database credentials and network access to MySQL are not. Connection configuration is read at process startup; network connections are opened lazily on catalogue requests. The buildpack must preserve the normal binary entrypoint. No asset copy settings or external filesystem storage are needed.

The image has not been tested with a specific buildpack provider; Linux builds and TLS-enabled MySQL integration tests have been verified separately. Logs go to stderr. `main.go` contains HTTP handlers; `database.go` contains connection configuration and SQL queries. HTTP routes are read-only, with no sessions, cookies, uploads, or local application data storage.
