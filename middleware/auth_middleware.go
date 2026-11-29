package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func RequiredAuth() gin.HandlerFunc{
	return func(context *gin.Context){
		tokenString := context.GetHeader("Authorization") // ambil token

		// apakah token sudah diberikan?
		if tokenString == "" || !strings.HasPrefix(tokenString, "Bearer "){
			context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error" : "Akses ditolak, token tidak ditemukan",
			})
			return
		}

		tokenString = strings.TrimPrefix(tokenString, "Bearer ")// hapus prefix "Bearer "

		//validasi token jwt
		token,_ := jwt.Parse(tokenString, func(token *jwt.Token)(interface{}, error){
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		// ambil data user dari token
		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid{
			context.Set("userID", int(claims["sub"].(float64)))
			context.Next()
		}else{
			context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "token tidak valid",
			})
		}
	}
}
