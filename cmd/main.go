// cmd/main.go
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"main/server/api/http/routes"
	"main/server/core/container"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load(".env")

	container, err := container.NewContainer()
	if err != nil {
		log.Fatal(err)
	}

	app := fiber.New()

	routes.Register(app, container.Controller)

	// Run server in goroutine
	go func() {
		log.Println("Server running on :" + container.Config.AppPort)
		if err := app.Listen(":" + container.Config.AppPort); err != nil {
			log.Println("Fiber stopped:", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit
	log.Println("Shutting down server...")

	// Give Fiber time to finish requests
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Println("Fiber shutdown error:", err)
	}

	// Close all dependencies
	container.Close()

	log.Println("Server exited properly")
}
