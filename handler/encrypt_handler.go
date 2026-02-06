package handler

import (
	"ocbc-be/service"

	"github.com/gin-gonic/gin"
)

type EncryptHandler struct {
	Service service.EncryptService
}

func NewEncryptHandler(s service.EncryptService) *EncryptHandler {
	return &EncryptHandler{s}
}

func (h *EncryptHandler) Shift(c *gin.Context) {
	var requestBody service.Input

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	res := h.Service.Shift(requestBody)

	c.JSON(200, gin.H{
		"string": res,
	})
}

func (h *EncryptHandler) Unshift(c *gin.Context) {
	var requestBody service.Input
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	res := h.Service.Unshift(requestBody)
	c.JSON(200, gin.H{
		"string": res,
	})
}
