package main

// import "fmt"
import (
	"log"
	"order-service/config"
	"order-service/controllers"
	"order-service/middleware"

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

		api.GET("/products", controllers.GetProducts)
		api.GET("/products/:id", controllers.GetProductById)
		

		api.POST("/auth/register", controllers.RegisterUser)
		api.POST("/auth/login", controllers.LoginUser)

		protected := api.Group("/")
		protected.Use(middleware.RequiredAuth())
		{
			protected.GET("/auth/me", controllers.GetCurrentUser)
			protected.POST("/products", controllers.CreateProduct)
			protected.PUT("/products/:id", controllers.UpdateProduct)
			protected.DELETE("/products/:id", controllers.DeleteProduct)

			protected.POST("/order", controllers.CreateOrderProduct)
			protected.GET("/order/:id", controllers.GetOrderById)
			protected.GET("/order", controllers.GetAllOrderByUser)
			protected.PUT("/order/:id/cancel", controllers.CancelOrder)
		}
	}
	server.Run(":8080")
}

