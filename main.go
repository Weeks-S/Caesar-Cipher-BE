package main

import (
	"ocbc-be/handler"
	"ocbc-be/service"
	"github.com/gin-gonic/gin"
)

func main(){
	r := gin.Default()

	encryptService := service.NewEncryptService()
	encryptHandler := handler.NewEncryptHandler(encryptService)

	api := r.Group("/api/v1")

	api.POST("/shift", encryptHandler.Shift)
	api.POST("/unshift", encryptHandler.Unshift)

	r.Run(":8080")
}