
package controllers

import (
    "fmt"
    "net/http"
    "order-service/config"
    "order-service/models"
    "time"

	"errors"
    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
    "gorm.io/gorm/clause"
)

type OrderInput struct {
    Quantity  int  `json:"quantity" binding:"required"`
    ProductID uint `json:"productId" binding:"required"`
}

func CreateOrderProduct(context *gin.Context) {
    userID, exists := context.Get("userID")

    if !exists {
        context.JSON(http.StatusUnauthorized, gin.H{
            "error": "User tidak ditemukan",
        })
        return
    }

    var input OrderInput

    // Validasi request body
    if err := context.ShouldBindJSON(&input); err != nil {
        context.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

    // Validasi quantity
    if input.Quantity <= 0 {
        context.JSON(http.StatusBadRequest, gin.H{
            "error": "Quantity harus lebih dari 0",
        })
        return
    }

    // Generate order code
    CodeOrder := fmt.Sprintf(
        "OR-%sP%dU%d",
        time.Now().Format("20060102"),
        input.ProductID,
        userID.(int),
    )

    var orderData models.Order

    // Database transaction
    err := config.DB.Transaction(func(tx *gorm.DB) error {

        // Ambil produk dan kunci row selama transaksi
        var product models.Product

        if err := tx.Clauses(clause.Locking{
            Strength: "UPDATE",
        }).First(&product, input.ProductID).Error; err != nil {
            return err
        }

        // Periksa ketersediaan stok
        if product.Stock < input.Quantity {
            return fmt.Errorf("stok produk tidak mencukupi")
        }

        // Kurangi stok produk
        product.Stock -= input.Quantity

        if err := tx.Save(&product).Error; err != nil {
            return err
        }

        // Buat data order
        orderData = models.Order{
            OrderCode: CodeOrder,
            Quantity:  input.Quantity,
            UserID:    userID.(int),
            ProductID: int(input.ProductID),
        }

        // Simpan order ke database
        if err := tx.Create(&orderData).Error; err != nil {
            return err
        }

        return nil
    })

    // Jika transaksi gagal
    if err != nil {
        if err.Error() == "stok produk tidak mencukupi" {
            context.JSON(http.StatusBadRequest, gin.H{
                "error": err.Error(),
            })
            return
        }

        if err == gorm.ErrRecordNotFound {
            context.JSON(http.StatusNotFound, gin.H{
                "error": "Produk tidak ditemukan",
            })
            return
        }

        context.JSON(http.StatusInternalServerError, gin.H{
            "error": "Gagal melakukan order",
        })
        return
    }

    // Jika berhasil, ambil kembali data order beserta relasinya
	var result models.Order

	if err := config.DB.
		Preload("User").
		Preload("Product").
		First(&result, orderData.ID).Error; err != nil {

		context.JSON(http.StatusInternalServerError, gin.H{
			"error": "Order berhasil dibuat, tetapi gagal mengambil detail order",
		})
		return
	}

	// Kirim response
	context.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil melakukan order",
		"order":   result,
	})
}



func GetOrderById(context *gin.Context) {
    var order models.Order

    userID, exists := context.Get("userID")

    if !exists {
        context.JSON(http.StatusUnauthorized, gin.H{
            "error": "User tidak ditemukan",
        })
        return
    }

    orderId := context.Param("id")

    err := config.DB.
        Where("id = ? AND user_id = ?", orderId, userID).
        First(&order).Error

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            context.JSON(http.StatusNotFound, gin.H{
                "error": "Order tidak ditemukan",
            })
            return
        }

        context.JSON(http.StatusInternalServerError, gin.H{
            "error": "Gagal mengambil data order",
        })
        return
    }

    context.JSON(http.StatusOK, gin.H{
        "message": "Detail order product berhasil diambil",
        "order":   order,
    })
}


func GetAllOrderByUser(context *gin.Context) {
    var orders []models.Order

    // Ambil userID dari middleware
    userID, exists := context.Get("userID")

    if !exists {
        context.JSON(http.StatusUnauthorized, gin.H{
            "error": "User tidak ditemukan",
        })
        return
    }

    // Ambil semua order milik user
    err := config.DB.
        Where("user_id = ?", userID).
        Order("created_at DESC").
        Find(&orders).Error

    if err != nil {
        context.JSON(http.StatusInternalServerError, gin.H{
            "error": "Gagal mengambil data order",
        })
        return
    }

    context.JSON(http.StatusOK, gin.H{
        "message": "Daftar order berhasil diambil",
        "total":   len(orders),
        "orders":  orders,
    })
}


func CancelOrder(context *gin.Context) {
    userID, exists := context.Get("userID")

    if !exists {
        context.JSON(http.StatusUnauthorized, gin.H{
            "error": "User tidak ditemukan",
        })
        return
    }

    // Validasi tipe userID
    uid, ok := userID.(int)
    if !ok {
        context.JSON(http.StatusInternalServerError, gin.H{
            "error": "Format userID tidak valid",
        })
        return
    }

    // Ambil ID order dari URL
    orderID := context.Param("id")

    // Database transaction
    err := config.DB.Transaction(func(tx *gorm.DB) error {
        var order models.Order

        // Lock order agar tidak dibatalkan secara bersamaan
        if err := tx.Clauses(clause.Locking{
            Strength: "UPDATE",
        }).First(&order, orderID).Error; err != nil {
            return err
        }

        // Pastikan order milik user yang login
        if order.UserID != uid {
            return errors.New("order tidak ditemukan")
        }

        // Pastikan order belum pernah dibatalkan
        if order.Status == "cancelled" {
            return errors.New("order sudah dibatalkan")
        }

        // Pastikan hanya order pending yang bisa dibatalkan
        if order.Status != "pending" {
            return errors.New("order tidak dapat dibatalkan")
        }

        // Ambil dan lock produk
        var product models.Product

        if err := tx.Clauses(clause.Locking{
            Strength: "UPDATE",
        }).First(&product, order.ProductID).Error; err != nil {
            return err
        }

        // Kembalikan stok produk
        product.Stock += order.Quantity

        if err := tx.Save(&product).Error; err != nil {
            return err
        }

        // Update status order
        if err := tx.Model(&order).Update(
            "status", "cancelled",
        ).Error; err != nil {
            return err
        }

        return nil
    })

    // Penanganan error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            context.JSON(http.StatusNotFound, gin.H{
                "error": "Order atau produk tidak ditemukan",
            })
            return
        }

        switch err.Error() {
        case "order tidak ditemukan":
            context.JSON(http.StatusNotFound, gin.H{
                "error": "Order tidak ditemukan",
            })

        case "order sudah dibatalkan":
            context.JSON(http.StatusBadRequest, gin.H{
                "error": err.Error(),
            })

        case "order tidak dapat dibatalkan":
            context.JSON(http.StatusBadRequest, gin.H{
                "error": err.Error(),
            })

        default:
            context.JSON(http.StatusInternalServerError, gin.H{
                "error": "Gagal membatalkan order",
            })
        }

        return
    }

    context.JSON(http.StatusOK, gin.H{
        "message": "Order berhasil dibatalkan dan stok berhasil dikembalikan",
    })
}
