package models

import "gorm.io/gorm"

// Product represents a single product in the database.
// GORM will automatically use 'ID' as the primary key.
type Product struct {
	gorm.Model
	Name  string  `gorm:"not null" json:"name" binding:"required"`
	Price float64 `gorm:"not null" json:"price" binding:"required"`
}

