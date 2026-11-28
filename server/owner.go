package server

import (
	"log"
	"strings"
)

type Request struct {
	Cmd     Command
	ReplyCh chan string
}

func RunOwner(aof *AOF, requests <-chan Request, store *Store) {
	// requests <-chan Request is a receive only channel
	// that means it receives from channel to variable
	// or receiving from channel

	for req := range requests {
		response := SafeDispatch(req.Cmd, store)
		if aof != nil && IsWrite(req.Cmd.Name) && !strings.HasPrefix(response, "-") {
			if err := aof.Append(req.Cmd); err != nil {
				log.Printf("append to log failed for %q: %v", req.Cmd.Name, err)
				response = ErrorReply("ERR failed to write to the append-only file")
			}
		}
		req.ReplyCh <- response
	}
}
