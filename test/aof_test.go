package test

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/UditBhatt1/redis_compatible_server/server"
)

func TestEncodeCommand(t *testing.T) {
	tests := []struct {
		name string
		cmd  server.Command
		want string
	}{
		{"ping", server.Command{Name: "PING"}, "*1\r\n$4\r\nPING\r\n"},
		{"set", server.Command{Name: "SET", Args: []string{"a", "hello"}}, "*3\r\n$3\r\nSET\r\n$1\r\na\r\n$5\r\nhello\r\n"},
		{"del many", server.Command{Name: "DEL", Args: []string{"a", "b"}}, "*3\r\n$3\r\nDEL\r\n$1\r\na\r\n$1\r\nb\r\n"},
		{"empty value", server.Command{Name: "SET", Args: []string{"a", ""}}, "*3\r\n$3\r\nSET\r\n$1\r\na\r\n$0\r\n\r\n"},
		{"value with CRLF", server.Command{Name: "SET", Args: []string{"a", "x\r\ny"}}, "*3\r\n$3\r\nSET\r\n$1\r\na\r\n$4\r\nx\r\ny\r\n"},
		{"multi-byte", server.Command{Name: "SET", Args: []string{"k", "é"}}, "*3\r\n$3\r\nSET\r\n$1\r\nk\r\n$2\r\né\r\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := server.EncodeCommand(tc.cmd)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}

			// round trip: the parser must read back what we encoded
			back, err := server.Parser(bufio.NewReader(bytes.NewReader([]byte(got))))
			if err != nil {
				t.Fatalf("parser failed on encoded bytes: %v", err)
			}
			if back.Name != tc.cmd.Name || !slices.Equal(back.Args, tc.cmd.Args) {
				t.Errorf("round trip: got %q %q, want %q %q", back.Name, back.Args, tc.cmd.Name, tc.cmd.Args)
			}
		})
	}
}

func TestAOFAppend(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.aof")
	first := server.Command{Name: "SET", Args: []string{"a", "1"}}
	second := server.Command{Name: "DEL", Args: []string{"a"}}

	aof, err := server.OpenAOF(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []server.Command{first, second} {
		if err := aof.Append(c); err != nil {
			t.Fatal(err)
		}
	}
	if err := aof.Close(); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := server.EncodeCommand(first) + server.EncodeCommand(second)
	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAOFReopenKeepsOldContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.aof")
	first := server.Command{Name: "SET", Args: []string{"a", "1"}}
	second := server.Command{Name: "SET", Args: []string{"b", "2"}}

	for _, c := range []server.Command{first, second} { // two separate open/close rounds
		aof, err := server.OpenAOF(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := aof.Append(c); err != nil {
			t.Fatal(err)
		}
		if err := aof.Close(); err != nil {
			t.Fatal(err)
		}
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := server.EncodeCommand(first) + server.EncodeCommand(second)
	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
