package main

import (
	"log"
	"os"

	"github.com/Articlik185/go-task-scheduler/pkg/db"
	"github.com/Articlik185/go-task-scheduler/pkg/server"
)

func main() {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	err := server.Run(port)
	if err != nil {
		log.Fatal(err)
	}
}
