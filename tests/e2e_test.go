package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"webrtc-xray/internal/api"
	"github.com/gin-gonic/gin"
)

func TestCallToConfigE2E(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ts := api.NewServer(map[string]struct{}{ "e2etoken":{} })
	req := httptest.NewRequest("POST", "/call/start", strings.NewReader(`{"provider":"vk","accounts":["A","B"]}`))
	req.Header.Add("Authorization", "Bearer e2etoken")
	w := httptest.NewRecorder()
	ts.Engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("bad REST code: %v", w.Code)
	}
	resp := w.Body.String()
	if !strings.Contains(resp, "serverConfig") || !strings.Contains(resp, "clientConfig") {
		t.Fatalf("not both configs present in e2e: %s", resp)
	}
}
