package controllers

import (
	"net/http"
	"order-service/config"
	"order-service/models"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthInputRegister struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type AuthInputLogin struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func RegisterUser(context *gin.Context) {
	var input AuthInputRegister

	//validation
	err := context.ShouldBindJSON(&input)
	if err != nil {
		context.JSON(http.StatusBadRequest,
		gin.H{
			"error": err.Error(),
		},)
		return
	}

	//hash password
	hashedPassword, errHash := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if errHash != nil {
		context.JSON(http.StatusBadRequest,
		gin.H{
			"error": "Gagal enkripsi password",
		},)
		return
	}

	//simpan ke DB
	user:= models.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: string(hashedPassword),
	}

	userCreated := config.DB.Create(&user).Error

	if userCreated != nil {
		context.JSON(http.StatusBadRequest,
		gin.H{
			"error": "email sudah digunakan",
		},)
		return
	}

	context.JSON(http.StatusCreated,
		gin.H{
			"message": "User berhasil didaftarkan",
			"user": gin.H{
				"id":    user.ID,
				"name":  user.Name,
				"email": user.Email,
				"products": user.Products,
			},
		},)
}


func LoginUser(context *gin.Context){
	var input AuthInputLogin

	//validation
	err := context.ShouldBindJSON(&input)
	if err != nil {
		context.JSON(http.StatusBadRequest,
		gin.H{
			"error": err.Error(),
		},)
		return
	}

	var user models.User
	userData := config.DB.Where("email = ?", input.Email).First(&user).Error
	if userData != nil {
		context.JSON(http.StatusUnauthorized,
		gin.H{
			"error": "email belum terdaftar",
		},)
		return
	}

	errMatchPassword := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))

	if errMatchPassword != nil {
		context.JSON(http.StatusUnauthorized,
		gin.H{
			"error": "password salah",
		},)
		return
	}
	//buat token

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID, 
		"exp": time.Now().Add(time.Hour * 24 * 7).Unix(),
	})

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		context.JSON(http.StatusInternalServerError,
		gin.H{
			"error": "gagal membuat token",
		},)
		return
	}

	context.JSON(http.StatusOK,
		gin.H{
			"message": "login berhasil",
			"token": tokenString,
			"user": gin.H{
				"id":    user.ID,
				"name":  user.Name,
				"email": user.Email,
				"products": user.Products,
			},
		},)

}

func GetCurrentUser(context *gin.Context){
	// ambil userID
	userId, exist := context.Get("userID")
	if !exist{
		context.JSON(http.StatusUnauthorized,
		gin.H{
			"error": "tidak authentication",
		},)
		return
	}

	var user models.User

	userData := config.DB.Select("id", "name", "email").First(&user, userId).Error

	if userData != nil{
		context.JSON(http.StatusNotFound,
		gin.H{
			"error": "user tidak ditemukan",
		},)
		return
	}

	context.JSON(http.StatusOK,
		gin.H{
			"user": gin.H{
				"id": user.ID,
				"name": user.Name,
				"email": user.Email,
				"Products": user.Products,
			},
		},)
}