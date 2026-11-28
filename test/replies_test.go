package test

import (
	"testing"

	"github.com/UditBhatt1/redis_compatible_server/server"
)

func TestReplyHelpers(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"simple string OK", server.SimpleString("OK"), "+OK\r\n"},
		{"simple string PONG", server.SimpleString("PONG"), "+PONG\r\n"},

		{"error ERR", server.ErrorReply("ERR unknown command 'x'"), "-ERR unknown command 'x'\r\n"},
		{"error other kind", server.ErrorReply("WRONGTYPE bad type"), "-WRONGTYPE bad type\r\n"},

		{"integer zero", server.Integer(0), ":0\r\n"},
		{"integer one", server.Integer(1), ":1\r\n"},
		{"integer negative", server.Integer(-1), ":-1\r\n"},

		{"bulk string", server.BulkString("hello"), "$5\r\nhello\r\n"},
		{"bulk empty", server.BulkString(""), "$0\r\n\r\n"},
		{"bulk multi-byte", server.BulkString("é"), "$2\r\né\r\n"},
		{"bulk contains CRLF", server.BulkString("a\r\nb"), "$4\r\na\r\nb\r\n"},
		{"error strips newlines", server.ErrorReply("ERR bad\r\nname"), "-ERR bad  name\r\n"},
		{"null bulk", server.NullBulk(), "$-1\r\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
}
