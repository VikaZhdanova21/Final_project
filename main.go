package main

import (
	"first/3107/internal/app"
	"first/3107/internal/storage"
	"log"
	"os"
)

func main() {
	// create a logger
	logger := log.New(os.Stdout, "INFO: ", log.LstdFlags)

	// connect to the database
	if err := storage.Init("scheduler.db", logger); err != nil {
		logger.Fatal("error initializing database:", err)
	}

	// create and configure the server
	srv := app.NewServer(logger)

	// start the server
	if err := srv.Start(); err != nil {
		logger.Fatal("Error starting server: ", err)
	}
}
