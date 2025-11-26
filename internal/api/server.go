package api

import (
	"github.com/gin-gonic/gin"
)

type Server struct {
	Engine *gin.Engine
}

func NewServer(validTokens map[string]struct{}) *Server {
	r := gin.Default()
	r.Use(AuthMiddleware(validTokens))
	r.Use((&RateLimiter{}).Middleware())
	r.Use(AuditLogMiddleware())

	ctrl := NewCallController()
	RegisterRoutes(r, ctrl)

	return &Server{Engine: r}
}

func (s *Server) Run(addr string) error {
	return s.Engine.Run(addr)
}
