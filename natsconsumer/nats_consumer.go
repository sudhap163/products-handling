package natsconsumer

import (
	"encoding/json"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"productswithchannelsandgoroutines/models"
)

// StartConsumer subscribes to NATS subjects and processes incoming messages.
func StartConsumer(nc *nats.Conn) {
	log.Println("NATS consumer started...")

	// Subscribe to the 'products.created' subject.
	if _, err := nc.Subscribe("products.created", func(msg *nats.Msg) {
		var product models.Product
		if err := json.Unmarshal(msg.Data, &product); err != nil {
			log.Printf("Error unmarshaling 'products.created' message: %v", err)
			return
		}
		log.Printf("NATS Consumer received 'products.created' event. Product: %s (ID: %d)", product.Name, product.ID)
		// Simulate some processing time.
		time.Sleep(1 * time.Second)
	}); err != nil {
		log.Fatalf("Failed to subscribe to 'products.created': %v", err)
	}

	// Subscribe to the 'products.updated' subject.
	if _, err := nc.Subscribe("products.updated", func(msg *nats.Msg) {
		var product models.Product
		if err := json.Unmarshal(msg.Data, &product); err != nil {
			log.Printf("Error unmarshaling 'products.updated' message: %v", err)
			return
		}
		log.Printf("NATS Consumer received 'products.updated' event. Product: %s (ID: %d)", product.Name, product.ID)
		// Simulate some processing time.
		time.Sleep(1 * time.Second)
	}); err != nil {
		log.Fatalf("Failed to subscribe to 'products.updated': %v", err)
	}

	// Subscribe to the 'products.deleted' subject.
	if _, err := nc.Subscribe("products.deleted", func(msg *nats.Msg) {
		var product models.Product
		if err := json.Unmarshal(msg.Data, &product); err != nil {
			log.Printf("Error unmarshaling 'products.deleted' message: %v", err)
			return
		}
		log.Printf("NATS Consumer received 'products.deleted' event. Product: %s (ID: %d)", product.Name, product.ID)
		// Simulate some processing time.
		time.Sleep(1 * time.Second)
	}); err != nil {
		log.Fatalf("Failed to subscribe to 'products.deleted': %v", err)
	}

	log.Println("NATS consumer subscribed to topics. Waiting for messages...")
}
