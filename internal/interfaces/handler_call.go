package interfaces

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"webrtc-xray/internal/domain"
)

func (s *HTTPServer) HandleCall(c *gin.Context) {
	var req domain.CallRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := s.callService.CreateCall(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
