package models

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	OrderCode string `json:"orderCode"` // input
	Quantity int `json:"quantity" binding:"required"`// input

	UserID int `json:"userId"`
	User User `gorm:"foreignKey:UserID" json:"user"`

	ProductID int `json:"productId"` // input
	Product Product `gorm:"foreignKey:ProductID" json:"product"`

	Status string `gorm:"default:pending" json:"status"`

}
