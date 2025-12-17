package main

import (
	"flag"
	"log"
	"os"

	"github.com/Vadim-Makhnev/microservices-go/internal/adapters/db"
	"github.com/Vadim-Makhnev/microservices-go/internal/adapters/grpc"
	"github.com/Vadim-Makhnev/microservices-go/internal/application/core/api"
)

type config struct {
	port int
	db   struct {
		dsn string
	}
}

func main() {
	var cfg config

	flag.StringVar(&cfg.db.dsn, "db-dsn", os.Getenv("USER_DB_DSN"), "PostgreSQL DSN")
	flag.IntVar(&cfg.port, "port", 4000, "gRPC server port")

	flag.Parse()

	db, err := db.NewAdapter(cfg.db.dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database. Error: %v", err)
	}

	api := api.NewApplication(db)
	app := grpc.NewAdapter(api, 4000)

	app.Run()
}
