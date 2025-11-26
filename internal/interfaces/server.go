package interfaces

import (
	"github.com/gin-gonic/gin"
	"log"
	"webrtc-xray/internal/app"
	"webrtc-xray/internal/domain"
	"webrtc-xray/internal/infrastructure"
)

type HTTPServer struct {
	r *gin.Engine
	callService domain.CallService
}

func NewHTTPServer() *HTTPServer {
	r := gin.Default()
	webrtcBuilder := infrastructure.NewPionWebRTCBuilder()
	xrayBuilder := infrastructure.NewVLESSWebRTCXRayBuilder()
	callService := app.NewCallService(webrtcBuilder, xrayBuilder)
	server := &HTTPServer{r: r, callService: callService}
	server.registerRoutes()
	return server
}

func (s *HTTPServer) Run() {
	log.Println("Starting HTTP server on :8080")
	err := s.r.Run(":8080")
	if err != nil {
		log.Fatal(err)
	}
}

func (s *HTTPServer) registerRoutes() {
	s.r.POST("/call", s.HandleCall)
}
