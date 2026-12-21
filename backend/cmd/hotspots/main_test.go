package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"daily-hot/backend/hotspots"
	"daily-hot/backend/internal/testdb"
	"github.com/joho/godotenv"
)

func TestParseCommand(t *testing.T) {
	for _, test := range []struct {
		args        []string
		command, id string
	}{
		{[]string{"collect"}, "collect", ""},
		{[]string{"collect", "weibo"}, "collect", "weibo"},
		{[]string{"worker"}, "worker", ""},
		{[]string{"worker", "weibo"}, "", ""},
		{[]string{"collect", ""}, "", ""},
		{[]string{"unrecognized"}, "", ""},
	} {
		command, id, err := parseCommand(test.args)
		if command != test.command || id != test.id || (err != nil) != (test.command == "") {
			t.Fatalf("%v: got %q %q %v", test.args, command, id, err)
		}
	}
}

func TestCollectOnePlatformMySQLE2E(t *testing.T) {
	binary := os.Getenv("RELANG_TEST_BINARY")
	dsn := os.Getenv("RELANG_TEST_MYSQL_DSN")
	if binary == "" || dsn == "" {
		t.Skip("the full-stack test runner supplies the executable and test database")
	}
	db, _ := testdb.Open(t, "RELANG_TEST_MYSQL_DSN")
	store := hotspots.Store{DB: db}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	day := now.In(time.FixedZone("Beijing", 8*60*60)).Format(hotspots.DateLayout)
	// Clear only this test's platform in the dedicated test database.
	if _, err := db.ExecContext(ctx, "DELETE FROM topics WHERE snapshot_date = ? AND platform = 'reels'", day); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "DELETE FROM snapshots WHERE snapshot_date = ? AND platform = 'reels'", day); err != nil {
		t.Fatal(err)
	}

	var otherCalls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/reels" {
			otherCalls.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"date":   r.URL.Query().Get("date"),
			"topics": []map[string]string{{"id": "cli-reel", "title": "测试短视频", "value": "321"}},
		})
	}))
	defer upstream.Close()

	command := exec.CommandContext(ctx, binary, "collect", "reels")
	command.Env = []string{
		"MYSQL_DSN=" + dsn, "HOTSPOTS_REELS_URL=" + upstream.URL + "/reels",
		"HOTSPOTS_GOOGLE_URL=" + upstream.URL + "/google",
	}
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("targeted command failed: %v %s", err, output)
	}
	if otherCalls.Load() != 0 {
		t.Fatal("another configured platform received a request")
	}
	api := httptest.NewServer(hotspots.Handler(store))
	defer api.Close()
	res, err := http.Get(api.URL + "/api/snapshots?date=" + day)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var result hotspots.BoardResponse
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	for _, snapshot := range result.Snapshots {
		if snapshot.Platform == "reels" && !snapshot.Sample && len(snapshot.Topics) == 1 && snapshot.Topics[0].ID == "cli-reel" {
			return
		}
	}
	t.Fatal("targeted command did not publish the requested platform")
}

func TestEnvironmentFileMySQLE2E(t *testing.T) {
	binary := os.Getenv("RELANG_TEST_BINARY")
	dsn := os.Getenv("RELANG_TEST_MYSQL_DSN")
	if binary == "" || dsn == "" {
		t.Skip("the full-stack test runner supplies the executable and test database")
	}
	db, config := testdb.Open(t, "RELANG_TEST_MYSQL_DSN")
	dir := t.TempDir()
	dev := []byte("MYSQL_DSN='invalid-dev-dsn'\n")
	for _, file := range []string{".env", ".env.development", ".env.production"} {
		if err := os.WriteFile(filepath.Join(dir, file), dev, 0600); err != nil {
			t.Fatal(err)
		}
	}
	testSettings := map[string]string{
		"MYSQL_USER": config.User, "MYSQL_PASSWORD": config.Passwd, "MYSQL_DATABASE": config.DBName,
	}
	switch config.Net {
	case "unix":
		testSettings["MYSQL_SOCKET"] = config.Addr
	case "tcp":
		host, port, err := net.SplitHostPort(config.Addr)
		if err != nil {
			t.Fatal("test DSN must include a MySQL host and port")
		}
		testSettings["MYSQL_HOST"], testSettings["MYSQL_PORT"] = host, port
	default:
		t.Fatal("a TCP or Unix socket DSN is required")
	}
	if err := godotenv.Write(testSettings, filepath.Join(dir, ".env.test")); err != nil {
		t.Fatal("cannot write test dotenv")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	for _, operation := range []string{"migrate", "seed"} {
		cmd := exec.CommandContext(ctx, binary, operation)
		cmd.Dir = dir
		cmd.Env = []string{"APP_ENV=test"}
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s with dotenv failed: %v %s", operation, err, output)
		}
	}
	rows, err := (hotspots.Store{DB: db}).Snapshots(ctx, "2026-12-19")
	if err != nil || len(rows) != 6 || !rows[0].Sample {
		t.Fatalf("expected six example snapshots from Go's dotenv connection, got %d (%v)", len(rows), err)
	}
}

func TestBrowserMySQLTarget(t *testing.T) {
	integration, _ := testdb.Open(t, "RELANG_TEST_MYSQL_DSN")
	browser, _ := testdb.Open(t, "RELANG_BROWSER_MYSQL_DSN")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var integrationID, browserID string
	if err := integration.QueryRowContext(ctx, "SELECT @@server_uuid").Scan(&integrationID); err != nil {
		t.Fatal("cannot identify the integration MySQL server")
	}
	if err := browser.QueryRowContext(ctx, "SELECT @@server_uuid").Scan(&browserID); err != nil {
		t.Fatal("cannot identify the browser MySQL server")
	}
	if integrationID == browserID {
		t.Fatal("the integration and browser tests need independent MySQL instances")
	}
}
