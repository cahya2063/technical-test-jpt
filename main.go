package main

// import "fmt"
import (
	"log"
	"order-service/config"
	"order-service/controllers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)
func main(){
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	config.ConnectDatabase()

	server := gin.Default() // membuat router baru

	api:=server.Group("/api")
	{

		api.POST("/products", controllers.CreateProduct)
		api.GET("/products", controllers.GetProducts)
		api.GET("/products/:id", controllers.GetProductById)
		api.PUT("/products/:id", controllers.UpdateProduct)
		api.DELETE("/products/:id", controllers.DeleteProduct)
	}

	server.Run(":8080")
}

