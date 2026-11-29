package models

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	// Id          int
	gorm.Model
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description" binding:"required"`
	Price       float64 `json:"price" binding:"required"`
	Stock       int     `json:"stock" binding:"required"`
	UserID	  	int     `json:"user_id"`
    User        User    `gorm:"foreignKey:UserID" json:"-"`
	DateTime    time.Time `json:"datetime" binding:"required"`
}

