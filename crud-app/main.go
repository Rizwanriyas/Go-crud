package main

import (
	"crud-app/config"
	"crud-app/models"
	"crud-app/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to Postgres
	config.ConnectDB()

	// Auto migrate models
	config.DB.AutoMigrate(&models.User{})

	r := gin.Default()
	routes.UserRoutes(r)

	log.Println("Server running at :8080")
	r.Run(":8080")
}
