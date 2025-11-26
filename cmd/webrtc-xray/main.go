package main

import (
	"webrtc-xray/internal/api"
)

func main() {
	validTokens := map[string]struct{}{"testtoken": {}}
	srv := api.NewServer(validTokens)
	if err := srv.Run(":8080"); err != nil {
		panic(err)
	}
}
