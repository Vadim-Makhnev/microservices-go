package main

import (
	"flag"
	"log"
	"os"
	"time"

	"github.com/Vadim-Makhnev/microservices-go/config"
	"github.com/Vadim-Makhnev/microservices-go/internal/adapters/db"
	"github.com/Vadim-Makhnev/microservices-go/internal/adapters/grpc"
	"github.com/Vadim-Makhnev/microservices-go/internal/application/core/api"
)

func main() {
	var cfg config.Config

	flag.StringVar(&cfg.DB.DSN, "db-dsn", "", "PostgreSQL DSN")
	flag.StringVar(&cfg.JWT.Secret, "jwt-secret", "", "JWT Secret Key")
	flag.DurationVar(&cfg.JWT.Expiry, "jwt-expiry", 30*time.Minute, "JWT Expiry Duration")
	flag.IntVar(&cfg.Port, "port", 4000, "gRPC server port")

	flag.Parse()

	if cfg.DB.DSN == "" {
		cfg.DB.DSN = os.Getenv("USER_DB_DSN")
	}
	if cfg.JWT.Secret == "" {
		cfg.JWT.Secret = os.Getenv("JWT_SECRET")
	}

	db, err := db.NewAdapter(cfg.DB.DSN)
	if err != nil {
		log.Fatalf("Failed to connect to database. Error: %v", err)
	}

	api := api.NewApplication(db)
	app := grpc.NewAdapter(api, cfg)

	app.Run()
}
