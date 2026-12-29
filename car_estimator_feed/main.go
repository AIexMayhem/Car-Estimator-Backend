package main

import (
	"github.com/nikita-itmo-gh-acc/car_estimator_api_contracts/identity"

	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"log/slog"

	"github.com/icecarti/feed_service/database"
	"github.com/icecarti/feed_service/grpc_server"
	"github.com/icecarti/feed_service/services"
	"github.com/joho/godotenv"
)

func setupLogger(env, filename string) (*slog.Logger, error) {
	var out io.Writer
	if filename != "" {
		f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
		if err != nil {
			return nil, fmt.Errorf("unable to open log file: %w", err)
		}
		out = f
	} else {
		out = os.Stdout
	}

	lvl := slog.LevelInfo
	if env == "local" {
		lvl = slog.LevelDebug
	}

	handler := slog.NewTextHandler(out, &slog.HandlerOptions{
		AddSource: true,
		Level:     lvl,
	})
	return slog.New(handler), nil
}

func main() {
	_ = godotenv.Load()

	env := os.Getenv("ENV")
	logFile := os.Getenv("LOG_FILE")
	dbAddr := os.Getenv("DB_ADDR")
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	if _, err := identity.Key(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
	logger, err := setupLogger(env, logFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: logger setup failed: %v\n", err)
		os.Exit(1)
	}

	logger.Info("Logger initialized", "env", env, "log_file", logFile)

	cfg := &database.Config{
		Driver:   "postgres",
		Addr:     dbAddr,
		User:     dbUser,
		Password: dbPass,
		DBName:   dbName,
	}
	var conn database.Connection
	if err := conn.Init(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: DB init failed: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()
	if raw := os.Getenv("DB_MAX_OPEN"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			logger.Error("invalid DB_MAX_OPEN")
			os.Exit(1)
		}
		conn.DB().SetMaxOpenConns(n)
	}

	logger.Info("Database connected", "addr", dbAddr, "db_name", dbName)

	if err := database.Migrate(cfg, "database/migrations"); err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: migrations apply failed: %v\n", err)
		os.Exit(1)
	}

	logger.Info("Migrations applied successfully")

	listingRepo := database.NewListingRepository(conn.DB())
	favoriteRepo := database.NewFavoriteRepository(conn.DB())

	feedSvc := services.NewFeedService(listingRepo, favoriteRepo)

	grpcSrv := grpc_server.NewGRPCServer(":50052", feedSvc, logger)
	go func() {
		if err := grpcSrv.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "FATAL: gRPC server failed: %v\n", err)
			os.Exit(1)
		}
	}()
	logger.Info("FeedService is running on :50052")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Info("Shutdown signal received; stopping gRPC server...")

	grpcSrv.Stop()

	logger.Info("gRPC server stopped. Exiting.")
}
