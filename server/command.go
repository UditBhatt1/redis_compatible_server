package server

import (
	"fmt"
	"log"
	"runtime/debug"
	"strings"
)

type Command struct {
	Name string
	Args []string
}

type Handler func(store *Store, args []string) string

type CommandEntry struct {
	handler Handler
	//arity >= 0 means exactly that many agruments
	// arity < 0 means atleast -arity args

	arity int
	write bool //what commands can write to the disk // default is false

}

var commands = map[string]CommandEntry{
	"PING": {handler: ping, arity: 0},
	"SET":  {handler: set, arity: 2, write: true},
	"GET":  {handler: get, arity: 1},
	"DEL":  {handler: del, arity: -1, write: true},
}

func ping(_ *Store, args []string) string {
	return SimpleString("PONG")
}

func set(store *Store, args []string) string {
	store.Set(args[0], args[1])
	return SimpleString("OK")
}

func get(store *Store, args []string) string {
	value, ok := store.Get(args[0])
	if !ok {
		return NullBulk()
	}
	return BulkString(value)
}

func del(store *Store, args []string) string {
	count := 0
	for _, key := range args {
		deleted := store.Delete(key)
		if deleted {
			count++
		}
	}
	return Integer(count)
}

func ArityCheck(arity, n int) bool {
	if arity >= 0 {
		return n == arity
	}
	return n >= -arity
}

func IsWrite(name string) bool {
	entry, ok := commands[strings.ToUpper(name)]

	return ok && entry.write
}

func Dispatch(cmd Command, store *Store) string {
	entry, ok := commands[strings.ToUpper(cmd.Name)]
	if !ok {
		return ErrorReply(fmt.Sprintf("ERR unknown command '%s'", cmd.Name))
	}
	if !ArityCheck(entry.arity, len(cmd.Args)) {
		return ErrorReply(fmt.Sprintf("ERR wrong number of arguments for '%s' command",
			strings.ToLower(cmd.Name)))
	}
	return entry.handler(store, cmd.Args)
}

func SafeDispatch(cmd Command, store *Store) (reply string) {
	defer func() {

		if r := recover(); r != nil {
			log.Printf("panic in command %q : %v\n%s", cmd.Name, r, debug.Stack())
			reply = ErrorReply("ERR internal error")
		}
	}()

	return Dispatch(cmd, store)
}
