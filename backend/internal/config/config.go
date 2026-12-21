package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"path/filepath"
	"strconv"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

type Values struct {
	files  map[string]string
	lookup func(string) (string, bool)
}

const DatabaseName = "daily_hot"

// Load reads configuration for the environment selected by the parent process.
func Load(dir string, lookup func(string) (string, bool)) (Values, error) {
	env, _ := lookup("APP_ENV")
	if env == "" {
		env = "development"
	}
	values := Values{files: make(map[string]string), lookup: lookup}
	names := []string{}
	switch env {
	case "development":
		names = append(names, ".env", ".env.local")
	case "test", "production":
	default:
		return Values{}, errors.New("APP_ENV must be development, test, or production")
	}
	names = append(names, ".env."+env, ".env."+env+".local")
	for _, name := range names {
		fields, err := godotenv.Read(filepath.Join(dir, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			// The parser's error can contain the original line, including a secret.
			return Values{}, fmt.Errorf("cannot load %s: check file permissions and dotenv syntax", name)
		}
		for key, value := range fields {
			values.files[key] = value
		}
	}
	return values, nil
}

func (v Values) Get(key string) string {
	if value, ok := v.lookup(key); ok {
		return value
	}
	return v.files[key]
}

func (v Values) MySQLDSN() (string, error) {
	if dsn := v.Get("MYSQL_DSN"); dsn != "" {
		parsed, err := mysql.ParseDSN(dsn)
		if err != nil {
			return "", errors.New("invalid MYSQL_DSN")
		}
		if parsed.DBName != DatabaseName {
			return "", fmt.Errorf("MYSQL_DSN must select the %s database", DatabaseName)
		}
		return dsn, nil
	}
	mysqlConfig := mysql.NewConfig()
	mysqlConfig.User = v.Get("MYSQL_USER")
	mysqlConfig.Passwd = v.Get("MYSQL_PASSWORD")
	if configured := v.Get("MYSQL_DATABASE"); configured != "" && configured != DatabaseName {
		return "", fmt.Errorf("MYSQL_DATABASE must be %s", DatabaseName)
	}
	mysqlConfig.DBName = DatabaseName
	if mysqlConfig.User == "" {
		return "", errors.New("set MYSQL_USER or MYSQL_DSN")
	}
	if socket := v.Get("MYSQL_SOCKET"); socket != "" {
		mysqlConfig.Net, mysqlConfig.Addr = "unix", socket
	} else {
		host, port := v.Get("MYSQL_HOST"), v.Get("MYSQL_PORT")
		if host == "" {
			host = "127.0.0.1"
		}
		if port == "" {
			port = "3306"
		}
		if value, err := strconv.ParseUint(port, 10, 16); err != nil || value == 0 {
			return "", errors.New("MYSQL_PORT must be a valid TCP port")
		}
		mysqlConfig.Net, mysqlConfig.Addr = "tcp", net.JoinHostPort(host, port)
	}
	return mysqlConfig.FormatDSN(), nil
}
