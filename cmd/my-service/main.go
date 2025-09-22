package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"gin_me/internal/app"
)

func main() {
	// Create a new application
	application := app.NewApp()

	// Initialize application
	if err := application.Initialize(); err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}

	// Setup signal handling for graceful shutdown
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)

	// Run the application in a goroutine
	done := make(chan bool, 1)
	go func() {
		if err := application.Run(); err != nil {
			log.Printf("Application error: %v", err)
		}
		done <- true
	}()

	// Wait for interrupt signal
	<-signalChan
	log.Println("Shutting down...")
}
