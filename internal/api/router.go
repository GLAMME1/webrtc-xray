package api

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, ctrl *CallController) {
	r.POST("/call/start", ctrl.StartCall)
	r.GET("/call/status/:id", ctrl.StatusCall)
	r.POST("/call/finish/:id", ctrl.FinishCall)
}
