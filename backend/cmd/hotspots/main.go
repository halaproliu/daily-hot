package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"daily-hot/backend/fixtures"
	"daily-hot/backend/hotspots"
	"daily-hot/backend/internal/config"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		slog.Error("hotspots", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	command, platform, err := parseCommand(args)
	if err != nil {
		return err
	}
	settings, err := config.Load(".", os.LookupEnv)
	if err != nil {
		return err
	}
	dsn, err := settings.MySQLDSN()
	if err != nil {
		return err
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return errors.New("invalid MySQL DSN")
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	store := hotspots.Store{DB: db}

	switch command {
	case "migrate":
		return store.Migrate(ctx)
	case "seed":
		return fixtures.Seed(ctx, store)
	case "collect", "worker":
		var feeds map[string]hotspots.Feed
		if platform != "" {
			feeds, err = hotspots.ConfiguredFeed(settings.Get, platform)
		} else {
			feeds, err = hotspots.ConfiguredFeeds(settings.Get)
		}
		if err != nil {
			return err
		}
		collector := hotspots.Collector{Store: store, Feeds: feeds, Client: hotspots.FeedClient()}
		if command == "worker" {
			return collector.Run(ctx)
		}
		return collector.Collect(ctx, time.Now())
	case "serve":
		addr := settings.Get("HTTP_ADDR")
		if addr == "" {
			addr = "127.0.0.1:8080"
		}
		server := &http.Server{
			Addr: addr, Handler: hotspots.Handler(store),
			ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second,
		}
		go func() {
			<-ctx.Done()
			shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = server.Shutdown(shutdown)
		}()
		slog.Info("hotspot API listening", "address", addr)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	default:
		return fmt.Errorf("unknown command %q", command)
	}
}

func parseCommand(args []string) (command, platform string, err error) {
	if len(args) == 1 {
		switch args[0] {
		case "migrate", "seed", "serve", "collect", "worker":
			return args[0], "", nil
		}
		return "", "", fmt.Errorf("unknown command %q", args[0])
	}
	if len(args) == 2 && args[0] == "collect" && args[1] != "" {
		return "collect", args[1], nil
	}
	return "", "", errors.New("usage: hotspots migrate|seed|serve|worker|collect [platform]")
}
