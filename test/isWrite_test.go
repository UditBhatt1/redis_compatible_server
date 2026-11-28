package test

import (
	"testing"

	"github.com/UditBhatt1/redis_compatible_server/server"
)

func TestIsWrite(t *testing.T) {
	tests := []struct {
		name string
		cmd  string
		want bool
	}{
		{"SET", "SET", true},
		{"set lowercase", "set", true},
		{"DEL", "DEL", true},
		{"del mixed case", "dEl", true},
		{"GET", "GET", false},
		{"PING", "PING", false},
		{"unknown", "nope", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := server.IsWrite(tc.cmd); got != tc.want {
				t.Errorf("isWrite(%q) = %v, want %v", tc.cmd, got, tc.want)
			}
		})
	}
}
