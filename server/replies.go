package server

import (
	"fmt"
	"strings"
)

//created for replies given to client after successful command
//helper functions

func SimpleString(s string) string {
	return fmt.Sprintf("+%s\r\n", s)
}

func BulkString(s string) string {
	if len(s) == 0 {
		return "$0\r\n\r\n"
	}
	return fmt.Sprintf("$%d\r\n%s\r\n", len(s), s)
}

func NullBulk() string {
	return "$-1\r\n"
}

func Integer(n int) string {
	return fmt.Sprintf(":%d\r\n", n)
}

// if client sends \r\n in the string so replace with blank spaces
// so that the reply massage dont get cutoff by redis-cli (client)
var newlineReplacer = strings.NewReplacer("\r", " ", "\n", " ")

func ErrorReply(s string) string {
	return "-" + newlineReplacer.Replace(s) + "\r\n"
}
