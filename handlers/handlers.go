package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
	"productswithchannelsandgoroutines/models"
	"productswithchannelsandgoroutines/taskqueue"
)

// CreateProduct handles the POST request to create a new product.
func CreateProduct(db *gorm.DB, taskChannel chan<- taskqueue.Task, nc *nats.Conn) gin.HandlerFunc {
	return func(c *gin.Context) {
		var newProduct models.Product
		if err := c.ShouldBindJSON(&newProduct); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Use GORM to create the new record in the database.
		result := db.Create(&newProduct)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product"})
			return
		}

		// Send a task to the channel
		task := taskqueue.Task{Message: fmt.Sprintf("New product created: %s (ID: %d)", newProduct.Name, newProduct.ID)}
		taskChannel <- task

		// Publish event to NATS
		productJSON, err := json.Marshal(newProduct)
		if err != nil {
			log.Printf("Failed to marshal product to JSON: %v", err)
		} else {
			if err := nc.Publish("products.created", productJSON); err != nil {
				log.Printf("Failed to publish 'products.created' event: %v", err)
			}
		}

		c.JSON(http.StatusCreated, newProduct)
	}
}

// GetProducts handles the GET request to retrieve all products.
func GetProducts(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		name := c.Query("name")
		var products []models.Product

		// Use GORM to find products, with optional filtering.
		if name != "" {
			db.Where("name LIKE ?", "%"+name+"%").Find(&products)
		} else {
			db.Find(&products)
		}

		c.JSON(http.StatusOK, products)
	}
}

// GetProduct handles the GET request to retrieve a single product by ID.
func GetProduct(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var product models.Product
		// Use GORM to find the first record matching the ID.
		result := db.First(&product, id)
		if result.Error != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}

		c.JSON(http.StatusOK, product)
	}
}

// UpdateProduct handles the PUT request to update an existing product.
func UpdateProduct(db *gorm.DB, taskChannel chan<- taskqueue.Task, nc *nats.Conn) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var updatedProduct models.Product
		if err := c.ShouldBindJSON(&updatedProduct); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var product models.Product
		// Find the product by ID before updating.
		result := db.First(&product, id)
		if result.Error != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}

		// Update the found product with the new data.
		db.Model(&product).Updates(updatedProduct)

		// Send a task to the channel
		task := taskqueue.Task{Message: fmt.Sprintf("Product updated (ID: %s)", id)}
		taskChannel <- task

		// Publish event to NATS
		updatedProduct.ID = product.ID // Ensure the JSON has the correct ID
		productJSON, err := json.Marshal(updatedProduct)
		if err != nil {
			log.Printf("Failed to marshal product to JSON: %v", err)
		} else {
			if err := nc.Publish("products.updated", productJSON); err != nil {
				log.Printf("Failed to publish 'products.updated' event: %v", err)
			}
		}

		c.JSON(http.StatusOK, gin.H{"message": "Product updated successfully"})
	}
}

// DeleteProduct handles the DELETE request to delete a product by ID.
func DeleteProduct(db *gorm.DB, taskChannel chan<- taskqueue.Task, nc *nats.Conn) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var product models.Product
		// Find the product by ID before deleting.
		result := db.First(&product, id)
		if result.Error != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}

		// Use GORM to delete the record.
		db.Delete(&product)

		// Send a task to the channel
		task := taskqueue.Task{Message: fmt.Sprintf("Product deleted (ID: %s)", id)}
		taskChannel <- task

		// Publish event to NATS
		productJSON, err := json.Marshal(product)
		if err != nil {
			log.Printf("Failed to marshal product to JSON: %v", err)
		} else {
			if err := nc.Publish("products.deleted", productJSON); err != nil {
				log.Printf("Failed to publish 'products.deleted' event: %v", err)
			}
		}

		c.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
	}
}
