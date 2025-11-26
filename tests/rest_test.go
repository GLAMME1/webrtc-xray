package tests

import (
	"net/http"
	"testing"
	"net/http/httptest"
	"webrtc-xray/internal/api"
	"github.com/gin-gonic/gin"
	"strings"
)

func TestRESTStartCall(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ts := api.NewServer(map[string]struct{}{ "token": {} })
	req := httptest.NewRequest("POST", "/call/start", strings.NewReader(`{"provider":"vk","accounts":["A","B"]}`))
	req.Header.Add("Authorization", "Bearer token")
	w := httptest.NewRecorder()
	ts.Engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("bad code: %v", w.Code)
	}
	if !strings.Contains(w.Body.String(), "serverConfig") {
		t.Fatal("no serverConfig returned")
	}
}

func TestStartCallAuthRequired(t *testing.T) {
	// TODO: поднять тестовый сервер, проверить 401
	gin.SetMode(gin.TestMode)
	ts := api.NewServer(map[string]struct{}{"token": {}})
	req := httptest.NewRequest("POST", "/call/start", strings.NewReader(`{"provider":"vk","accounts":["A","B"]}`))
	// Без токена!
	w := httptest.NewRecorder()
	ts.Engine.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("should be unauthorized, got: %v", w.Code)
	}
	
}

func TestStartCallVKSuccess(t *testing.T) {
	// TODO: эмулировать provider (мок), assert валидные serverConfig/clientConfig
	gin.SetMode(gin.TestMode)
	ts := api.NewServer(map[string]struct{}{"token": {}})
	req := httptest.NewRequest("POST", "/call/start", strings.NewReader(`{"provider":"vk","accounts":["A","B"]}`))
	req.Header.Add("Authorization", "Bearer token")
	w := httptest.NewRecorder()
	ts.Engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("bad code: %v", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "serverConfig") || !strings.Contains(body, "clientConfig") {
		t.Fatal("missing configs in REST response")
	}
}

func TestStatusCall(t *testing.T) {
	// TODO: create call, get call status (mock provider)
	gin.SetMode(gin.TestMode)
	ts := api.NewServer(map[string]struct{}{"token": {}})
	req := httptest.NewRequest("GET", "/call/status/dummy_id", nil)
	req.Header.Add("Authorization", "Bearer token")
	w := httptest.NewRecorder()
	ts.Engine.ServeHTTP(w, req)
	// Сейчас всегда 200 (stub-флоу); если захотите внедрить call table — проверяйте логику статуса.
	if w.Code != http.StatusOK {
		t.Fatalf("status call should be success, got: %v", w.Code)
	}
}

func TestFinishCall(t *testing.T) {
	// TODO: create + finish, assert флоу вызова
	gin.SetMode(gin.TestMode)
	ts := api.NewServer(map[string]struct{}{"token": {}})
	req := httptest.NewRequest("POST", "/call/finish/dummy_id", nil)
	req.Header.Add("Authorization", "Bearer token")
	w := httptest.NewRecorder()
	ts.Engine.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("finish call should be success, got: %v", w.Code)
	}
}
