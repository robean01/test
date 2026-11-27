package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

type workshopStore interface {
	List(context.Context, string) ([]workshop, error)
	Find(context.Context, string) (workshop, error)
}

type mysqlWorkshopStore struct{ db *sql.DB }

const workshopColumns = "slug, title, category, duration, description"

func (s mysqlWorkshopStore) List(ctx context.Context, query string) ([]workshop, error) {
	// LOCATE treats search input literally, including SQL LIKE wildcards.
	rows, err := s.db.QueryContext(ctx, "SELECT "+workshopColumns+" FROM workshops WHERE LOCATE(LOWER(?), LOWER(CONCAT(title, ' ', category, ' ', description))) > 0 ORDER BY sort_order, slug", query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]workshop, 0)
	for rows.Next() {
		var item workshop
		if err := rows.Scan(&item.Slug, &item.Title, &item.Category, &item.Duration, &item.Description); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s mysqlWorkshopStore) Find(ctx context.Context, slug string) (workshop, error) {
	var item workshop
	err := s.db.QueryRowContext(ctx, "SELECT "+workshopColumns+" FROM workshops WHERE slug = ?", slug).Scan(&item.Slug, &item.Title, &item.Category, &item.Duration, &item.Description)
	return item, err
}

func databaseConfig() (*mysql.Config, error) {
	if driver := os.Getenv("DB_CONNECTION"); driver != "" && driver != "mysql" {
		return nil, errors.New("DB_CONNECTION must be mysql")
	}
	host, port := os.Getenv("DB_HOST"), os.Getenv("DB_PORT")
	user, password, name := os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_DATABASE")
	// The platform supplies both forms. DATABASE_URL takes precedence when set.
	if raw := os.Getenv("DATABASE_URL"); raw != "" {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "mysql" || u.Hostname() == "" || u.User == nil || u.RawQuery != "" || u.Fragment != "" {
			return nil, errors.New("invalid DATABASE_URL; expected mysql://user:password@host:port/database")
		}
		host, port, user = u.Hostname(), u.Port(), u.User.Username()
		password, _ = u.User.Password()
		name = strings.TrimPrefix(u.Path, "/")
	}
	if port == "" {
		port = "3306"
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 || host == "" || user == "" || name == "" {
		return nil, errors.New("missing or invalid database connection settings")
	}
	var pem []byte
	path := os.Getenv("DB_SSL_CA_FILE")
	if path == "" {
		path = os.Getenv("MYSQL_ATTR_SSL_CA")
	}
	if path != "" {
		pem, err = os.ReadFile(path)
		if err != nil {
			return nil, errors.New("cannot read database CA file")
		}
	} else {
		pem = []byte(os.Getenv("DB_SSL_CA"))
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		return nil, errors.New("a valid database CA certificate is required")
	}
	cfg := mysql.NewConfig()
	cfg.Net, cfg.Addr = "tcp", net.JoinHostPort(host, port)
	cfg.User, cfg.Passwd, cfg.DBName = user, password, name
	cfg.ParseTime = true
	cfg.Timeout, cfg.ReadTimeout, cfg.WriteTimeout = 5*time.Second, 5*time.Second, 5*time.Second
	cfg.TLS = &tls.Config{RootCAs: roots, ServerName: host, MinVersion: tls.VersionTLS12}
	if err := cfg.Apply(mysql.Charset("utf8mb4", "utf8mb4_unicode_ci")); err != nil {
		return nil, errors.New("invalid database charset")
	}
	return cfg, nil
}

func openDatabase() (*sql.DB, error) {
	cfg, err := databaseConfig()
	if err != nil {
		return nil, err
	}
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, errors.New("invalid MySQL configuration")
	}
	// No network access until an HTTP request asks for catalogue data.
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(3 * time.Minute)
	return db, nil
}
