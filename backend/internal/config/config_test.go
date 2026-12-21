package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
)

func writeConfig(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestEnvironmentPrecedence(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, ".env", "MYSQL_USER=base\nBASE_ONLY=dev\n")
	writeConfig(t, dir, ".env.local", "MYSQL_USER=generic-local\n")
	writeConfig(t, dir, ".env.development", "MYSQL_USER=dev\n")
	writeConfig(t, dir, ".env.development.local", "MYSQL_USER=dev-local\n")
	writeConfig(t, dir, ".env.test", "MYSQL_USER=test\n")
	writeConfig(t, dir, ".env.production", "MYSQL_USER=prod\n")
	for _, test := range []struct{ env, override, expected, base string }{
		{"", "", "dev-local", "dev"},
		{"development", "process-user", "process-user", "dev"},
		{"test", "", "test", ""},
		{"production", "", "prod", ""},
	} {
		t.Run(test.env+test.override, func(t *testing.T) {
			values, err := Load(dir, func(key string) (string, bool) {
				switch {
				case key == "APP_ENV":
					return test.env, test.env != ""
				case key == "MYSQL_USER":
					return test.override, test.override != ""
				default:
					return "", false
				}
			})
			if err != nil || values.Get("MYSQL_USER") != test.expected || values.Get("BASE_ONLY") != test.base {
				t.Fatalf("unexpected environment selection: %v", err)
			}
		})
	}
}

func TestMySQLDSN(t *testing.T) {
	for _, test := range []struct{ settings, network, address string }{
		{"MYSQL_HOST=::1\nMYSQL_PORT=3307\n", "tcp", "[::1]:3307"},
		{"MYSQL_SOCKET=/tmp/test.sock\n", "unix", "/tmp/test.sock"},
		{"", "tcp", "127.0.0.1:3306"},
	} {
		dir := t.TempDir()
		writeConfig(t, dir, ".env", test.settings+"MYSQL_USER=local\nMYSQL_PASSWORD='secret#literal$sign:@()'\nMYSQL_DATABASE=daily_hot\n")
		values, err := Load(dir, func(string) (string, bool) { return "", false })
		if err != nil {
			t.Fatal(err)
		}
		dsn, err := values.MySQLDSN()
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := mysql.ParseDSN(dsn)
		if err != nil || parsed.Passwd != "secret#literal$sign:@()" || parsed.Net != test.network ||
			parsed.Addr != test.address || parsed.User != "local" || parsed.DBName != "daily_hot" {
			t.Fatal("MySQL connection settings changed when formatting the DSN")
		}
		values.lookup = func(key string) (string, bool) { return "override@tcp(local:3306)/daily_hot", key == "MYSQL_DSN" }
		if dsn, err := values.MySQLDSN(); err != nil || dsn != "override@tcp(local:3306)/daily_hot" {
			t.Fatal("configured DSN was not preserved")
		}
	}
}

func TestInvalidConfiguration(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, ".env.test", "invalid-fixture-secret\n")
	if _, err := Load(dir, func(string) (string, bool) { return "test", true }); err == nil ||
		strings.Contains(err.Error(), "invalid-fixture-secret") {
		t.Fatal("malformed config was accepted or leaked its contents")
	}
	if _, err := Load(dir, func(string) (string, bool) { return "../production", true }); err == nil {
		t.Fatal("an unsupported environment was accepted")
	}
}

func TestDatabaseName(t *testing.T) {
	for _, test := range []struct {
		name, content string
		valid         bool
	}{
		{"default", "MYSQL_USER=local\n", true},
		{"explicit", "MYSQL_USER=local\nMYSQL_DATABASE=daily_hot\n", true},
		{"different database", "MYSQL_USER=local\nMYSQL_DATABASE=another_db\n", false},
		{"legacy DSN", "MYSQL_DSN=local@tcp(127.0.0.1:3306)/daily_hot_preview\n", false},
		{"malformed DSN", "MYSQL_DSN='secret-with-invalid-syntax'\n", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			writeConfig(t, dir, ".env.test", test.content)
			values, err := Load(dir, func(key string) (string, bool) { return "test", key == "APP_ENV" })
			if err != nil {
				t.Fatal(err)
			}
			dsn, err := values.MySQLDSN()
			if test.valid {
				config, parseErr := mysql.ParseDSN(dsn)
				if err != nil || parseErr != nil || config.DBName != DatabaseName {
					t.Fatal("expected the daily_hot database")
				}
			} else if err == nil || strings.Contains(err.Error(), "secret-with-invalid-syntax") {
				t.Fatal("invalid database settings were accepted or leaked")
			}
		})
	}
}
