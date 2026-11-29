package controllers

import (
	"net/http"
	"order-service/config"
	"order-service/models"

	"github.com/gin-gonic/gin"
)

func CreateProduct(context *gin.Context) {
	userID,_ := context.Get("userID")

	var product models.Product

	err := context.ShouldBindJSON(&product);
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	product.UserID = userID.(int)

	config.DB.Create(&product)
	context.JSON(http.StatusCreated, gin.H{
		"message": "product berhasil dibuat",
		"product": product,
	})
}

func GetProducts(context *gin.Context) {
	var products []models.Product
	config.DB.Find(&products)
	context.JSON(http.StatusOK, gin.H{
		"message": "data product berhasil diambil",
		"product": products,
	})
}

func GetProductById(context *gin.Context) {
	var product models.Product

	productId := context.Param("id")
	var productData = config.DB.First(&product, productId).Error;
	if productData != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"error": "product tidak ditemukan",
		})
		return
	}

	config.DB.Find(&product)
	context.JSON(http.StatusOK, gin.H{
		"message": "data detail product berhasil diambil",
		"product": product,
	})
}

func UpdateProduct(context *gin.Context) {
	userID,_ := context.Get("userID")
	var product models.Product

	productId := context.Param("id")

	var productData = config.DB.First(&product, productId).Error;
	if productData != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"error": "product tidak ditemukan",
		})
		return
	}

	if product.UserID != userID.(int){
		context.JSON(http.StatusForbidden, gin.H{
			"error": "kamu tidak bisa update produk user lain",
		})
		return
	}

	var input models.Product
	err := context.ShouldBindJSON(&input);
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	config.DB.Model(&product).Updates(input)
	context.JSON(http.StatusOK, gin.H{
		"message": "Berhasil update data produk",
		"product": product,
	})
}

func DeleteProduct(context *gin.Context){
	userID,_ := context.Get("userID")
	var product models.Product

	productId := context.Param("id")

	var productData = config.DB.First(&product, productId).Error;
	if productData != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"error": "product tidak ditemukan",
		})
		return
	}
	if product.UserID != userID.(int){
		context.JSON(http.StatusForbidden, gin.H{
			"error": "kamu tidak bisa menghapus produk user lain",
		})
		return
	}

	// unscoped untuk force delete
	config.DB.Unscoped().Delete(&product)
	context.JSON(http.StatusOK, gin.H{
		"message": "Berhasil hapus data produk",
		// "product": product,
	})
}









