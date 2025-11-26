package api

import (
	"github.com/gin-gonic/gin"
)

// CallController реализует обработчики REST-запросов
// TODO: внедрить сервис звонков/бизнес-логику

type CallController struct{}

func NewCallController() *CallController { return &CallController{} }

func (ctrl *CallController) StartCall(c *gin.Context) {
	// TODO: реализовать
	   // имитируем либо реальную, либо тестовую генерацию A/B-конфига
	   c.JSON(200, gin.H{
		"call_id":       "mocked-id",
		"serverConfig":  gin.H{"mock": true},
		"clientConfig":  gin.H{"mock": true},
	})
}
func (ctrl *CallController) StatusCall(c *gin.Context) {
	// TODO: реализовать
	c.JSON(200, gin.H{"status": "progress"})
}
func (ctrl *CallController) FinishCall(c *gin.Context) {
	// TODO: реализовать
	c.JSON(200, gin.H{"status": "finished"})
}
