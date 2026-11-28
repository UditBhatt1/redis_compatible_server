package test

import (
	"testing"

	"github.com/UditBhatt1/redis_compatible_server/server"
)

func TestArityCheck(t *testing.T) {
	tests := []struct {
		name  string
		arity int
		n     int
		want  bool
	}{
		{"exact 0, got 0", 0, 0, true},
		{"exact 0, got 1", 0, 1, false},
		{"exact 2, got 2", 2, 2, true},
		{"exact 2, got 1", 2, 1, false},
		{"exact 2, got 3", 2, 3, false},
		{"at least 1, got 0", -1, 0, false},
		{"at least 1, got 1", -1, 1, true},
		{"at least 1, got 5", -1, 5, true},
		{"at least 2, got 1", -2, 1, false},
		{"at least 2, got 2", -2, 2, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := server.ArityCheck(tc.arity, tc.n); got != tc.want {
				t.Errorf("arityCheck(%d, %d) = %v, want %v", tc.arity, tc.n, got, tc.want)
			}
		})
	}
}
