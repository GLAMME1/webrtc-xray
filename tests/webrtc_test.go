package tests

import (
	"testing"
	"webrtc-xray/internal/transport"
)

func TestWebRTCTransport_MTUBuffer(t *testing.T) {
	tr, _ := transport.NewWebRTCTransport("turn:stub", "user", "pass", true)
	big := make([]byte, 2000)
	_, err := tr.Write(big)
	if err == nil {
		t.Fatal("MTU fail: expected error on huge payload")
	}

	tr2, _ := transport.NewWebRTCTransport("turn:stub", "user", "pass", true)
	resp := make([]byte, 10)
	copy(resp, []byte("abc"))
	_, _ = tr2.Write(resp)
	buf := make([]byte, 10)
	tr2.Read(buf) // locally не будет данных, но тест не должен panic
}
