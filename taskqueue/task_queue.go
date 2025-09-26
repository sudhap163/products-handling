package taskqueue

import (
	"log"
	"time"
)

// Task represents a unit of work to be processed by the worker.
type Task struct {
	Message string
}

// StartWorker starts a goroutine that listens for tasks on a channel
// and processes them.
func StartWorker(tasks <-chan Task) {
	log.Println("Background worker started...")

	// The for...range loop will continuously listen on the channel until it is closed.
	for task := range tasks {
		log.Printf("Worker received task: %s", task.Message)
		// Simulate a long-running process with a sleep.
		time.Sleep(2 * time.Second)
		log.Printf("Worker finished processing task: %s", task.Message)
	}

	log.Println("Background worker stopped.")
}
