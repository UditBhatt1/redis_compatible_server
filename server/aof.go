package server

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

// aof = append only file

type AOF struct {
	file *os.File
}

// sort of constructor
func OpenAOF(path string) (*AOF, error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return &AOF{file: f}, nil
}

func (a *AOF) Append(cmd Command) error {
	_, err := a.file.WriteString(EncodeCommand(cmd))
	return err
}

func (a *AOF) Close() error {
	return a.file.Close()
}

func EncodeCommand(cmd Command) string {
	var reply strings.Builder
	count := len(cmd.Args) + 1

	fmt.Fprintf(&reply, "*%d\r\n", count)
	reply.WriteString(BulkString(cmd.Name))
	for _, arg := range cmd.Args {
		reply.WriteString(BulkString(arg))
	}
	return reply.String()
}

func Replay(path string, store *Store) error {
	var goodOffSet int64 //number of bytes that was good in the file
	f, err := os.Open(path)

	// file doesnt exist
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	//some error couldnt open file
	if err != nil {
		return err
	}
	defer f.Close()

	reader := bufio.NewReader(f)

	for {
		command, err := Parser(reader)

		if err != nil {
			switch {
			case errors.Is(err, io.EOF):
				return nil

			case errors.Is(err, io.ErrUnexpectedEOF):

				log.Printf("The path of the file %s and offset is %d", path, goodOffSet)
				if err := os.Truncate(path, goodOffSet); err != nil {
					return err
				}
				return nil
			}
			return err
		}
		SafeDispatch(command, store)
		goodOffSet += int64(len(EncodeCommand(command)))
	}

}
