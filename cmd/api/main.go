package main

import (
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/maxkaiser11/wow-price-alerts/internal/blizzard"
)

type config struct {
	port int
	env  string
}

type application struct {
	config   config
	logger   *slog.Logger
	blizzard *blizzard.Client
}

const version = "1.0.0"

func main() {
	var cfg config

	flag.IntVar(&cfg.port, "port", 4000, "API server port")
	flag.StringVar(&cfg.env, "env", "development", "Enviornment (development|string|production)")
	flag.Parse()

	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using sys env")
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	app := &application{
		config:   cfg,
		logger:   logger,
		blizzard: blizzard.NewClient(os.Getenv("CLIENT_ID"), os.Getenv("CLIENT_SECRET"), "eu"),
	}

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.port),
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	logger.Info("starting server", "addr", srv.Addr, "env", cfg.env)

	err := srv.ListenAndServe()
	logger.Error(err.Error())
	os.Exit(1)
}
