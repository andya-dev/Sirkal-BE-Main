// cmd/main.go
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"main/server/api/http/middlewares"
	"main/server/api/http/routes"
	"main/server/core/container"

	"github.com/gofiber/fiber/v2"
	fiberRecover "github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load(".env")

	container, err := container.NewContainer()
	if err != nil {
		log.Fatal(err)
	}

	// 🔥 Context for Kafka consumer (lives as long as app lives)
	kafkaCtx, kafkaCancel := context.WithCancel(context.Background())
	defer kafkaCancel()

	// 🔥 Start Kafka consumer BEFORE server
	container.Kafka.StartConsumer(kafkaCtx, container.Service.HandleKafkaMessage)

	app := fiber.New(fiber.Config{
		BodyLimit: 1 * 1024 * 1024, // 10MB
	})

	// 🌍 Global middlewares (order matters)
	app.Use(fiberRecover.New()) // Panic protection
	app.Use(requestid.New())    // Request tracing
	app.Use(middlewares.RequestContext(container.Zap))

	app.Use(middlewares.Logger()) // Logging

	app.Use(middlewares.Helmet()) // Security headers

	app.Use(middlewares.Cors( // CORS (env-aware)
		container.Config.Env,
		container.Config.CorsOrigins,
	))

	// Routes
	routes.Register(app, container)

	// Run server in goroutine
	go func() {
		log.Println("Server running on 0.0.0.0:" + container.Config.AppPort)
		if err := app.Listen("0.0.0.0:" + container.Config.AppPort); err != nil {
			log.Println("Fiber stopped:", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit
	log.Println("Shutting down server...")

	kafkaCancel()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Println("Fiber shutdown error:", err)
	}

	// Close all dependencies (DB, Redis, etc)
	container.Close()

	log.Println("Server exited properly")
}
