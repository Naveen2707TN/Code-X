package controller

import "github.com/gin-gonic/gin"
import "backend/Service"

func CreateServer(port string) {
	run := gin.Default();

	run.GET("/", service.Hello)

	run.Run(port);
}