package controller

import (
	publiccontroller "backend/Controller/PublicController"
	"os"

	"github.com/gin-gonic/gin"
)

func StartServer() {
	run := gin.Default()

	port := os.Getenv("PORT")

	run.GET("/health", publiccontroller.HealthCheck)
	run.POST("/login", publiccontroller.Login_User)

	run.Run(port)
}
