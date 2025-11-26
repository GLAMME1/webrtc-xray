package main

import (
	"webrtc-xray/internal/interfaces"
)

func main() {
	server := interfaces.NewHTTPServer()
	server.Run()
}
