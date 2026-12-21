package testdb

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"daily-hot/backend/internal/config"
	"github.com/go-sql-driver/mysql"
)

// Open authorizes fixture writes only on a server with the explicit test sentinel.
func Open(t *testing.T, envKey string) (*sql.DB, *mysql.Config) {
	t.Helper()
	dsn := os.Getenv(envKey)
	if dsn == "" {
		t.Skipf("set %s for real MySQL tests", envKey)
	}
	parsed, err := mysql.ParseDSN(dsn)
	if err != nil || parsed.DBName != config.DatabaseName {
		t.Fatalf("%s must select the isolated %s test database", envKey, config.DatabaseName)
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal("cannot open the test database")
	}
	t.Cleanup(func() { db.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var marker string
	if err := db.QueryRowContext(ctx, "SELECT purpose FROM _relang_test_only WHERE id = 1").Scan(&marker); err != nil || marker != "relang-integration" {
		t.Fatalf("%s is missing the integration-test marker", envKey)
	}
	return db, parsed
}
