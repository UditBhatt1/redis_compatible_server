package test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/UditBhatt1/redis_compatible_server/server"
)

// ---------- helpers ----------

func mkCmd(name string, args ...string) server.Command {
	return server.Command{Name: name, Args: args}
}

// buildLog writes the commands to a new log file in a temp folder and returns its path.
func buildLog(t *testing.T, cmds []server.Command) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.aof")
	aof, err := server.OpenAOF(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, cmd := range cmds {
		if err := aof.Append(cmd); err != nil {
			t.Fatal(err)
		}
	}
	if err := aof.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// appendRaw adds raw bytes to the end of an existing file (used to fake a crash mid-write).
func appendRaw(t *testing.T, path, s string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(s); err != nil {
		t.Fatal(err)
	}
}

func encodedSize(cmds []server.Command) int64 {
	var n int64
	for _, cmd := range cmds {
		n += int64(len(server.EncodeCommand(cmd)))
	}
	return n
}

func fileSize(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Size()
}

// ---------- tests ----------

func TestReplayMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "does-not-exist.aof")
	store := server.NewStore()

	if err := server.Replay(path, store); err != nil {
		t.Fatalf("missing file should be a normal first run, got error: %v", err)
	}
	if _, ok := store.Get("a"); ok {
		t.Error("store should be empty")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Error("replay must not create the file")
	}
}

func TestReplay(t *testing.T) {
	tests := []struct {
		name   string
		cmds   []server.Command
		want   map[string]string
		absent []string
	}{
		{"empty file", nil, nil, []string{"a"}},
		{"one set", []server.Command{mkCmd("SET", "a", "1")}, map[string]string{"a": "1"}, nil},
		{"set then del", []server.Command{mkCmd("SET", "a", "1"), mkCmd("DEL", "a")}, nil, []string{"a"}},
		{"two sets, last wins", []server.Command{mkCmd("SET", "a", "1"), mkCmd("SET", "a", "2")}, map[string]string{"a": "2"}, nil},
		{"del of a missing key is harmless", []server.Command{mkCmd("DEL", "nope"), mkCmd("SET", "a", "1")}, map[string]string{"a": "1"}, nil},
		{"empty value and value with CRLF", []server.Command{mkCmd("SET", "a", "x\r\ny"), mkCmd("SET", "b", "")}, map[string]string{"a": "x\r\ny", "b": ""}, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := buildLog(t, tc.cmds)
			store := server.NewStore()

			if err := server.Replay(path, store); err != nil {
				t.Fatalf("replay failed: %v", err)
			}
			for k, v := range tc.want {
				if got, ok := store.Get(k); !ok || got != v {
					t.Errorf("key %q: got %q (exists=%v), want %q", k, got, ok, v)
				}
			}
			for _, k := range tc.absent {
				if _, ok := store.Get(k); ok {
					t.Errorf("key %q should not exist", k)
				}
			}
			// a healthy file must be left untouched
			if got := fileSize(t, path); got != encodedSize(tc.cmds) {
				t.Errorf("file size changed: got %d, want %d", got, encodedSize(tc.cmds))
			}
		})
	}
}

func TestReplayTruncatesCutOffTail(t *testing.T) {
	good := []server.Command{mkCmd("SET", "a", "1"), mkCmd("SET", "c", "3")}
	broken := server.EncodeCommand(mkCmd("SET", "b", "2"))

	// try every possible crash point inside the last command
	for cut := 1; cut < len(broken); cut++ {
		t.Run(fmt.Sprintf("cut after %d bytes", cut), func(t *testing.T) {
			path := buildLog(t, good)
			appendRaw(t, path, broken[:cut])

			store := server.NewStore()
			if err := server.Replay(path, store); err != nil {
				t.Fatalf("cut-off tail should be ignored, got error: %v", err)
			}
			if got, ok := store.Get("a"); !ok || got != "1" {
				t.Errorf("a: got %q (exists=%v), want 1", got, ok)
			}
			if got, ok := store.Get("c"); !ok || got != "3" {
				t.Errorf("c: got %q (exists=%v), want 3", got, ok)
			}
			if _, ok := store.Get("b"); ok {
				t.Error("the cut-off command must not be applied")
			}
			if got := fileSize(t, path); got != encodedSize(good) {
				t.Fatalf("file not trimmed: size %d, want %d", got, encodedSize(good))
			}

			// after trimming, new writes must not be glued onto garbage
			aof, err := server.OpenAOF(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := aof.Append(mkCmd("SET", "d", "4")); err != nil {
				t.Fatal(err)
			}
			if err := aof.Close(); err != nil {
				t.Fatal(err)
			}

			again := server.NewStore()
			if err := server.Replay(path, again); err != nil {
				t.Fatalf("second replay failed: %v", err)
			}
			for k, want := range map[string]string{"a": "1", "c": "3", "d": "4"} {
				if got, ok := again.Get(k); !ok || got != want {
					t.Errorf("after reopen, %s: got %q (exists=%v), want %q", k, got, ok, want)
				}
			}
		})
	}
}

func TestReplayRefusesDamagedMiddle(t *testing.T) {
	path := buildLog(t, []server.Command{mkCmd("SET", "a", "1")})
	appendRaw(t, path, "garbage\r\n")
	appendRaw(t, path, server.EncodeCommand(mkCmd("SET", "b", "2")))
	before := fileSize(t, path)

	err := server.Replay(path, server.NewStore())
	if err == nil {
		t.Fatal("expected an error for a damaged log")
	}
	var pe *server.ProtocolError
	if !errors.As(err, &pe) {
		t.Errorf("got %v, want a *ProtocolError", err)
	}
	if after := fileSize(t, path); after != before {
		t.Errorf("a damaged file must be left alone: size %d, was %d", after, before)
	}
}
