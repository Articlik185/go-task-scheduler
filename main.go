package main

import (
	"log"
	"os"

	"github.com/Articlik185/go-task-scheduler/pkg/db"
	"github.com/Articlik185/go-task-scheduler/pkg/server"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}
	if err := db.Init(dbFile); err != nil {
		return err
	}

	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("закрытие базы: %v", err)
		}
	}()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}
	return server.Run(port)
}
