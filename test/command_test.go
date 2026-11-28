package test

import (
	"testing"

	"github.com/UditBhatt1/redis_compatible_server/server"
)

func TestCommand(t *testing.T) {

	test := []struct {
		name string
		cmd  server.Command
		want string
	}{
		{"ping", server.Command{Name: "ping"}, "+PONG\r\n"},
		{"ping_uppercase", server.Command{Name: "PING"}, "+PONG\r\n"},
		{"unknown", server.Command{Name: "nope"}, "-ERR unknown command 'nope'\r\n"},
		{"ping extra arg", server.Command{Name: "ping", Args: []string{"x"}},
			"-ERR wrong number of arguments for 'ping' command\r\n"},
	}

	for _, tc := range test {
		store := server.NewStore()
		t.Run(tc.name, func(t *testing.T) {
			got := server.Dispatch(tc.cmd, store)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}

}

// c builds a Command, so rows stay short.
func c(name string, args ...string) server.Command {
	return server.Command{Name: name, Args: args}
}

func TestStringCommands(t *testing.T) {
	tests := []struct {
		name  string
		setup []server.Command // run first, replies ignored
		cmd   server.Command   // the command being checked
		want  string
	}{
		// SET
		{"set returns OK", nil, c("SET", "a", "hello"), "+OK\r\n"},
		{"set overwrites", []server.Command{c("SET", "a", "1"), c("SET", "a", "2")}, c("GET", "a"), "$1\r\n2\r\n"},

		// GET
		{"get existing", []server.Command{c("SET", "a", "hello")}, c("GET", "a"), "$5\r\nhello\r\n"},
		{"get missing", nil, c("GET", "nope"), "$-1\r\n"},
		{"get empty value is not null", []server.Command{c("SET", "a", "")}, c("GET", "a"), "$0\r\n\r\n"},

		// values are plain bytes
		{"value with space", []server.Command{c("SET", "a", "hello world")}, c("GET", "a"), "$11\r\nhello world\r\n"},
		{"value with CRLF", []server.Command{c("SET", "a", "x\r\ny")}, c("GET", "a"), "$4\r\nx\r\ny\r\n"},
		{"value multi-byte", []server.Command{c("SET", "a", "é")}, c("GET", "a"), "$2\r\né\r\n"},

		// keys are case-sensitive, command names are not
		{"keys case-sensitive", []server.Command{c("SET", "A", "x")}, c("GET", "a"), "$-1\r\n"},
		{"command name case-insensitive", []server.Command{c("sEt", "a", "1")}, c("gEt", "a"), "$1\r\n1\r\n"},

		// arity
		{"get no args", nil, c("GET"), "-ERR wrong number of arguments for 'get' command\r\n"},
		{"get two args", nil, c("GET", "a", "b"), "-ERR wrong number of arguments for 'get' command\r\n"},
		{"set one arg", nil, c("SET", "a"), "-ERR wrong number of arguments for 'set' command\r\n"},
		{"set three args", nil, c("SET", "a", "b", "c"), "-ERR wrong number of arguments for 'set' command\r\n"},

		// DEL
		{"del existing key", []server.Command{c("SET", "a", "1")}, c("DEL", "a"), ":1\r\n"},
		{"del missing key", nil, c("DEL", "nope"), ":0\r\n"},
		{"del several, some missing", []server.Command{c("SET", "a", "1"), c("SET", "b", "2")}, c("DEL", "a", "b", "c"), ":2\r\n"},
		{"del duplicate key counts once", []server.Command{c("SET", "a", "1")}, c("DEL", "a", "a"), ":1\r\n"},
		{"del removes the key", []server.Command{c("SET", "a", "1"), c("DEL", "a")}, c("GET", "a"), "$-1\r\n"},
		{"del only removes named keys", []server.Command{c("SET", "a", "1"), c("SET", "b", "2"), c("DEL", "a")}, c("GET", "b"), "$1\r\n2\r\n"},
		{"del no args", nil, c("DEL"), "-ERR wrong number of arguments for 'del' command\r\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := server.NewStore() // fresh per row, so rows can't leak into each other
			for _, s := range tc.setup {
				server.Dispatch(s, store)
			}
			got := server.Dispatch(tc.cmd, store)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
