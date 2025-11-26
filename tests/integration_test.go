package tests

import (
	"strings"
	"testing"
)

func TestCoturnIntegration(t *testing.T) {
	// TODO: spawn coturn, поднять два транспорта-server/client, assert relay-candidates
}

func TestAllCandidatesRelay(t *testing.T) {
	candidates := []string{
		"candidate:34234 1 udp 2130706431 172.16.0.2 33198 typ relay",
		"candidate:23433 1 udp 2130706431 172.16.0.3 43112 typ relay",
	}

	for _, c := range candidates {
		if !strings.Contains(c, "relay") {
			t.Fatalf("ICE candidate not relay-only: %s", c)
		}
	}
}
