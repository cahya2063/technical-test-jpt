package models

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	OrderCode string      `json:"orderCode"`
	UserID    int         `json:"userId"`
	User      User        `gorm:"foreignKey:UserID" json:"user"`
	Status    string      `gorm:"default:pending" json:"status"`
	Items     []OrderItem `gorm:"foreignKey:OrderID" json:"items"`
}