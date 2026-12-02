package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"order-service/config"
	"order-service/models"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	errInsufficientStock = errors.New("stok produk tidak mencukupi")
	errOrderNotOwned     = errors.New("order tidak ditemukan")
	errOrderCancelled    = errors.New("order sudah dibatalkan")
	errOrderNotPending   = errors.New("order tidak dapat dibatalkan")
	errOrderHasNoItems   = errors.New("order tidak memiliki item")
)

type OrderItemInput struct {
	ProductID uint `json:"productId" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required"`
}

type OrderInput struct {
	Items []OrderItemInput `json:"items" binding:"required,min=1,dive"`
}

func CreateOrderProduct(context *gin.Context) {
	userIDValue, exists := context.Get("userID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "User tidak ditemukan"})
		return
	}

	userID, ok := userIDValue.(int)
	if !ok {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Format userID tidak valid"})
		return
	}

	var input OrderInput
	if err := context.ShouldBindJSON(&input); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(input.Items) == 0 {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Order harus memiliki minimal satu produk"})
		return
	}

	// Jika productId yang sama dikirim lebih dari sekali, gabungkan quantity-nya.
	quantities := make(map[uint]int, len(input.Items))
	for _, item := range input.Items {
		if item.ProductID == 0 {
			context.JSON(http.StatusBadRequest, gin.H{"error": "productId harus lebih dari 0"})
			return
		}
		if item.Quantity <= 0 {
			context.JSON(http.StatusBadRequest, gin.H{"error": "Quantity harus lebih dari 0"})
			return
		}
		quantities[item.ProductID] += item.Quantity
	}

	// Selalu kunci produk menurut urutan ID yang sama agar transaksi paralel
	// memiliki risiko deadlock yang lebih rendah.
	productIDs := make([]uint, 0, len(quantities))
	for productID := range quantities {
		productIDs = append(productIDs, productID)
	}
	sort.Slice(productIDs, func(i, j int) bool {
		return productIDs[i] < productIDs[j]
	})

	var order models.Order
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		order = models.Order{
			UserID: userID,
			Status: "pending",
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		// ID order sudah tersedia setelah insert, sehingga dapat dipakai sebagai
		// bagian kode yang unik tanpa bergantung pada productId tertentu.
		order.OrderCode = fmt.Sprintf("OR-%s-%d", time.Now().Format("20060102"), order.ID)
		if err := tx.Model(&order).Update("order_code", order.OrderCode).Error; err != nil {
			return err
		}

		for _, productID := range productIDs {
			var product models.Product
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, productID).Error; err != nil {
				return err
			}

			quantity := quantities[productID]
			if product.Stock < quantity {
				return errInsufficientStock
			}

			product.Stock -= quantity
			if err := tx.Model(&product).Update("stock", product.Stock).Error; err != nil {
				return err
			}

			item := models.OrderItem{
				OrderID:   order.ID,
				ProductID: productID,
				Quantity:  quantity,
			}
			if err := tx.Omit("Product").Create(&item).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		switch {
		case errors.Is(err, errInsufficientStock):
			context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, gorm.ErrRecordNotFound):
			context.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		default:
			context.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal melakukan order"})
		}
		return
	}

	var result models.Order
	if err := config.DB.
		Preload("User").
		Preload("Items.Product").
		First(&result, order.ID).Error; err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"error": "Order berhasil dibuat, tetapi gagal mengambil detail order",
		})
		return
	}

	context.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil melakukan order",
		"order":   result,
	})
}

func GetOrderById(context *gin.Context) {
	var order models.Order

	userID, exists := context.Get("userID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "User tidak ditemukan"})
		return
	}

	err := config.DB.
		Preload("Items.Product").
		Where("id = ? AND user_id = ?", context.Param("id"), userID).
		First(&order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			context.JSON(http.StatusNotFound, gin.H{"error": "Order tidak ditemukan"})
			return
		}

		context.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data order"})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"message": "Detail order product berhasil diambil",
		"order":   order,
	})
}

func GetAllOrderByUser(context *gin.Context) {
	var orders []models.Order

	userID, exists := context.Get("userID")
	
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "User tidak ditemukan"})
		return
	}

	err := config.DB.
		Preload("Items.Product").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&orders).Error
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data order"})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"message": "Daftar order berhasil diambil",
		"total":   len(orders),
		"orders":  orders,
	})
}

func CancelOrder(context *gin.Context) {
	userIDValue, exists := context.Get("userID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "User tidak ditemukan"})
		return
	}

	userID, ok := userIDValue.(int)
	if !ok {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Format userID tidak valid"})
		return
	}

	orderID := context.Param("id")
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var order models.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, orderID).Error; err != nil {
			return err
		}
		if order.UserID != userID {
			return errOrderNotOwned
		}
		if order.Status == "cancelled" {
			return errOrderCancelled
		}
		if order.Status != "pending" {
			return errOrderNotPending
		}

		var items []models.OrderItem
		if err := tx.Where("order_id = ?", order.ID).Find(&items).Error; err != nil {
			return err
		}
		if len(items) == 0 {
			return errOrderHasNoItems
		}

		// Gabungkan jumlah per produk lalu kunci produk dengan urutan ID tetap.
		quantities := make(map[uint]int, len(items))
		for _, item := range items {
			quantities[item.ProductID] += item.Quantity
		}
		productIDs := make([]uint, 0, len(quantities))
		for productID := range quantities {
			productIDs = append(productIDs, productID)
		}
		sort.Slice(productIDs, func(i, j int) bool {
			return productIDs[i] < productIDs[j]
		})

		for _, productID := range productIDs {
			var product models.Product
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, productID).Error; err != nil {
				return err
			}
			product.Stock += quantities[productID]
			if err := tx.Model(&product).Update("stock", product.Stock).Error; err != nil {
				return err
			}
		}

		return tx.Model(&order).Update("status", "cancelled").Error
	})

	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			context.JSON(http.StatusNotFound, gin.H{"error": "Order atau produk tidak ditemukan"})
		case errors.Is(err, errOrderNotOwned):
			context.JSON(http.StatusNotFound, gin.H{"error": "Order tidak ditemukan"})
		case errors.Is(err, errOrderCancelled), errors.Is(err, errOrderNotPending):
			context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, errOrderHasNoItems):
			context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		default:
			context.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membatalkan order"})
		}
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"message": "Order berhasil dibatalkan dan stok berhasil dikembalikan",
	})
}