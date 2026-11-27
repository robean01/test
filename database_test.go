package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testCA(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test CA"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func TestDatabaseConfig(t *testing.T) {
	for _, key := range []string{"DATABASE_URL", "DB_SSL_CA_FILE", "MYSQL_ATTR_SSL_CA", "DB_SSL_CA"} {
		t.Setenv(key, "")
	}
	t.Setenv("DB_CONNECTION", "mysql")
	t.Setenv("DB_HOST", "mysql.internal")
	t.Setenv("DB_PORT", "3306")
	t.Setenv("DB_DATABASE", "catalogue")
	t.Setenv("DB_USERNAME", "reader")
	t.Setenv("DB_PASSWORD", "p@ss:/word")
	if _, err := databaseConfig(); err == nil {
		t.Fatal("missing CA must fail")
	}
	t.Setenv("DB_SSL_CA", "invalid")
	if _, err := databaseConfig(); err == nil {
		t.Fatal("invalid CA must fail")
	}
	t.Setenv("DB_SSL_CA", testCA(t))
	cfg, err := databaseConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TLS.InsecureSkipVerify || cfg.TLS.ServerName != "mysql.internal" || cfg.Passwd != "p@ss:/word" {
		t.Fatal("incorrect TLS or credential configuration")
	}
	t.Setenv("DATABASE_URL", "mysql://user:p%40ss%3A%2Fword@url.internal:3307/other")
	cfg, err = databaseConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "url.internal:3307" || cfg.DBName != "other" || cfg.Passwd != "p@ss:/word" {
		t.Fatal("URL not decoded correctly")
	}
	path := filepath.Join(t.TempDir(), "ca.crt")
	if err := os.WriteFile(path, []byte(testCA(t)), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DB_SSL_CA", "invalid ignored PEM")
	t.Setenv("MYSQL_ATTR_SSL_CA", path)
	if _, err := databaseConfig(); err != nil {
		t.Fatal("CA file alias was not used", err)
	}
	t.Setenv("DB_SSL_CA_FILE", path+"-missing")
	if _, err := databaseConfig(); err == nil {
		t.Fatal("unreadable preferred CA file must fail")
	}
}

func TestMySQLIntegration(t *testing.T) {
	if os.Getenv("MYSQL_TEST_DATABASE") != "1" {
		t.Skip("requires a disposable MySQL database seeded using database/catalogue.sql")
	}
	db, err := openDatabase()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	var status, cipher string
	if err := db.QueryRowContext(ctx, "SHOW SESSION STATUS LIKE 'Ssl_cipher'").Scan(&status, &cipher); err != nil || cipher == "" {
		t.Fatalf("TLS not active: %v", err)
	}
	store := mysqlWorkshopStore{db: db}
	items, err := store.List(ctx, "DESIGN")
	if err != nil || len(items) != 1 {
		t.Fatalf("search: %v / %d", err, len(items))
	}
	for _, query := range []string{"' OR 1=1 --", "%", "_"} {
		items, err := store.List(ctx, query)
		if err != nil || len(items) != 0 {
			t.Fatalf("literal search %q: %v / %d", query, err, len(items))
		}
	}
	_, err = store.Find(ctx, "' OR 1=1 --")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("slug injection: %v", err)
	}
	// Prove the read path uses live data, using a disposable row cleaned up below.
	_, err = db.ExecContext(ctx, "INSERT INTO workshops (slug,title,category,duration,description,sort_order) VALUES ('integration-go', 'Live database row', 'Test', '1 minute', 'From MySQL', 100)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.ExecContext(context.Background(), "DELETE FROM workshops WHERE slug='integration-go'")
	item, err := store.Find(ctx, "integration-go")
	if err != nil || item.Title != "Live database row" {
		t.Fatalf("live row: %v", err)
	}
	// Wrong trust root and wrong hostname must both reject the server certificate.
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_SSL_CA_FILE", "")
	t.Setenv("MYSQL_ATTR_SSL_CA", "")
	t.Setenv("DB_SSL_CA", testCA(t))
	bad, err := openDatabase()
	if err != nil {
		t.Fatal(err)
	}
	if err := bad.PingContext(ctx); err == nil {
		t.Error("untrusted CA accepted")
	}
	bad.Close()
	t.Setenv("DB_SSL_CA_FILE", os.Getenv("TEST_GOOD_CA_FILE"))
	t.Setenv("DB_HOST", os.Getenv("TEST_WRONG_HOST"))
	bad, err = openDatabase()
	if err != nil {
		t.Fatal(err)
	}
	if err := bad.PingContext(ctx); err == nil || !strings.Contains(err.Error(), "certificate") {
		t.Errorf("hostname verification failed: %v", err)
	}
	bad.Close()
}
