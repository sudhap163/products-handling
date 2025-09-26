package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"productswithchannelsandgoroutines/config"
	"productswithchannelsandgoroutines/database"
	"productswithchannelsandgoroutines/handlers"
	"productswithchannelsandgoroutines/natsconsumer"
	"productswithchannelsandgoroutines/taskqueue"
)

func main() {
	// Set Gin to release mode to reduce verbosity in production.
	// gin.SetMode(gin.ReleaseMode)

	// Load configuration from environment variables.
	cfg := config.LoadConfig()

	// Initialize the database connection.
	database.InitDB(cfg.DatabasePath)
	
	// Get the GORM DB instance.
	db := database.GetDB()

	// Connect to NATS.
	nc, err := nats.Connect(cfg.NatsURL)
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer nc.Close()
	log.Println("Connected to NATS server.")

	// Create a buffered channel for tasks.
	// The buffer size of 100 allows for handling bursts of requests without blocking.
	taskChannel := make(chan taskqueue.Task, 100)

	// Start the background worker in a separate goroutine.
	go taskqueue.StartWorker(taskChannel)

	// Start the NATS consumer in a separate goroutine.
	natsconsumer.StartConsumer(nc)

	// Initialize the Gin router.
	router := gin.Default()

	// Define API routes, passing the database connection to the handlers.
	router.POST("/products", handlers.CreateProduct(db, taskChannel, nc))
	router.GET("/products", handlers.GetProducts(db))
	router.GET("/products/:id", handlers.GetProduct(db))
	router.PUT("/products/:id", handlers.UpdateProduct(db, taskChannel, nc))
	router.DELETE("/products/:id", handlers.DeleteProduct(db, taskChannel, nc))

	// Start the Gin server in a separate goroutine.
	go func() {
		log.Printf("Server is running on http://localhost:%s", cfg.AppPort)
		if err := router.Run(":" + cfg.AppPort); err != nil {
			log.Fatalf("failed to run server: %v", err)
		}
	}()

	// Wait for an interrupt signal to gracefully shut down the application.
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Shutting down application...")
}
