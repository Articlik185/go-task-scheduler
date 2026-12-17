package main

import (
	"log"
	"os"

	"github.com/Articlik185/go-task-scheduler/pkg/server"
)

func main() {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	err := server.Run(port)
	if err != nil {
		log.Fatal(err)
	}
}
