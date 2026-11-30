<h1 align="center">redis_compatible_server</h1>

<p align="center">
  A small in-memory key-value server in Go that speaks the Redis wire protocol (RESP2),<br>
  so the real <code>redis-cli</code> can connect to it.
</p>

<p align="center">
  <img alt="Go version" src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white">
  <img alt="Status" src="https://img.shields.io/badge/status-learning%20project-blue">
  <img alt="Persistence" src="https://img.shields.io/badge/persistence-append--only%20file-green">
</p>

> [!NOTE]
> This is a learning project, built to understand network servers, wire protocols,
> concurrency and crash recovery. It is **not** production software.

## Contents

- [Features](#features)
- [Quick start](#quick-start)
- [Supported commands](#supported-commands)
- [How it works](#how-it-works)
- [Persistence and crash recovery](#persistence-and-crash-recovery)
- [Differences from real Redis](#differences-from-real-redis)
- [Tests](#tests)
- [Project layout](#project-layout)
- [Roadmap](#roadmap)

## Features

- **Real protocol.** Speaks RESP2, so the stock `redis-cli` works against it.
- **Many clients at once,** one goroutine per connection.
- **No locks.** All data lives in one map owned by a single "owner" goroutine;
  clients send it requests over a channel.
- **Durable writes.** `SET` and `DEL` are appended to an append-only file and
  replayed on startup, including repair of a file cut off by a crash.
- **Defensive parsing.** Length caps checked before any allocation, strict line
  endings, clean separation of protocol errors from connection errors.
- **Panic recovery.** A bug inside a command becomes an error reply instead of
  taking the whole server down.
- **Tested** with table-driven tests under the race detector.

## Quick start

Requirements: Go 1.22 or newer. `redis-cli` is optional
(on Ubuntu: `sudo apt install redis-tools`).

```bash
git clone https://github.com/UditBhatt1/redis_compatible_server
cd redis_compatible_server
go run .
```

The server listens on port **8090**. In another terminal:

```console
$ redis-cli -p 8090
127.0.0.1:8090> set name udit
OK
127.0.0.1:8090> get name
"udit"
127.0.0.1:8090> del name
(integer) 1
127.0.0.1:8090> get name
(nil)
```

No `redis-cli`? Send raw RESP bytes with `nc`:

```bash
printf '*1\r\n$4\r\nPING\r\n' | nc -N localhost 8090
```

Data is written to `appendonly.aof` in the folder you start the server from.
Stop the server, start it again from the same folder, and your keys are back.

## Supported commands

| Command | Arguments | Reply |
|---|---|---|
| `PING` | none | `PONG` |
| `SET` | `key value` (exactly two arguments, no options) | `OK` |
| `GET` | `key` | the value, or `(nil)` if the key does not exist |
| `DEL` | `key [key ...]` (one or more) | number of keys actually removed |
| `QUIT` | none | `OK`, then the connection is closed |

Command names are case-insensitive. Keys and values are case-sensitive and
binary-safe: they can contain spaces and even `\r\n`.

## How it works

```mermaid
flowchart LR
    C["redis-cli"] -->|"TCP :8090"| G["Connection goroutine<br/>(one per client)"]
    G -->|"raw bytes"| P["RESP parser"]
    P -->|"Command"| Q["Request channel<br/>(buffered)"]
    Q --> O["Owner goroutine"]
    O --> D["Dispatch + handler"]
    D --> S["Store<br/>(a Go map)"]
    O -->|"SET / DEL"| A["appendonly.aof"]
    O -->|"reply on the request's own channel"| G
```

**Parser.** TCP is a byte stream with no message boundaries, so each connection
reads through one `bufio.Reader`. Requests are RESP arrays of bulk strings.
Header lines are read by delimiter; bulk data is read by its announced length with
`io.ReadFull`, because a value may itself contain `\r\n`. Lengths are validated
against caps (5 MB per bulk string, 1024 items per command) *before* any memory is
allocated.

**Two kinds of errors.** A protocol error (bad bytes) gets an `-ERR` reply and the
connection is closed, because after bad bytes there is no safe place to resume.
An I/O error (client left, connection reset) just closes the connection. A client
that disconnects between commands is normal; one that disappears mid-command is
reported as an unexpected EOF.

**One owner goroutine.** Connection goroutines never touch the store. They send a
request carrying their own reply channel (buffer of one, so the owner never blocks
on a client that has gone) and wait for the answer. This gives sequential
execution, and a log whose order matches execution order.

**One dispatcher.** A table maps each command name to a handler and its argument
count, checked in one place. A negative count means "at least N", which is how
`DEL` accepts one or more keys.

The reasoning behind each choice, and where this server deliberately differs from
Redis, is written up in [DECISIONS.md](DECISIONS.md).

## Persistence and crash recovery

After a write command succeeds, its RESP encoding is appended to `appendonly.aof`
before the client gets its reply. On startup the file is read with the same parser
and replayed through the same dispatcher.

```mermaid
flowchart TD
    A["Start"] --> B{"appendonly.aof exists?"}
    B -- no --> E["Open the log and start serving"]
    B -- yes --> C["Replay commands through the parser and dispatcher"]
    C --> D{"How does the file end?"}
    D -- "cleanly" --> E
    D -- "last command cut off by a crash" --> F["Truncate to the last good command"] --> E
    D -- "damaged in the middle" --> G["Refuse to start"]
```

- A **cut-off last command** is ignored and the file is trimmed back to the last
  good command, so new writes are not glued onto garbage.
- A file **damaged in the middle** makes the server refuse to start. The log is
  the only copy of the data, so the server stops and lets a person decide, instead
  of silently serving partial data.

> [!WARNING]
> Every write is handed to the operating system before the reply is sent, so a
> crash of the server process does not lose acknowledged writes. The file is
> **not** explicitly `fsync`ed, so a power loss or kernel crash can still lose
> recent writes. An every-second `fsync` is the planned next step.

## Differences from real Redis

- RESP2 only. No inline (plain text) commands: the first byte of a request must
  be `*`.
- `SET` has no options (`EX`, `NX`, ...). A `DEL` of a key that does not exist is
  still written to the log.
- Stricter parsing: a bare `\n` instead of `\r\n` is rejected, and so are `*0` and
  `*-1` (Redis ignores them). The size caps are smaller.
- Error text follows Redis for the cases that were checked against it; see
  [DECISIONS.md](DECISIONS.md).

## Tests

```bash
go test -race ./...
```

The tests cover the parser (valid input, truncated input, every kind of bad
input), the dispatcher and the string commands, the reply encoders, the owner
goroutine, the log writer, and replay, including a cut at every possible byte
inside a half-written command.

## Project layout

<details>
<summary>Show the file layout</summary>

```text
main.go          starts the server
server/          package server
  tcp.go           listener and per-connection handler
  parser.go        RESP parser
  error.go         ProtocolError
  command*.go      command table, Dispatch, handlers
  replies.go       RESP reply encoders
  store.go         the key-value store
  owner*.go        the owner goroutine and its Request type
  aof.go           append-only file: encode, append, replay
test/            tests that use only the exported API
DECISIONS.md     design decisions and trade-offs
```

File names may differ slightly from this list.

</details>

## Roadmap

- [x] RESP2 parser with strict validation
- [x] `PING`, `SET`, `GET`, `DEL`, `QUIT`
- [x] Single owner goroutine, many concurrent clients
- [x] Append-only file, replay, and tail repair
- [x] Panic recovery around command execution
- [ ] Every-second `fsync`
- [ ] Log rewrite to shrink the file
- [ ] `EXPIRE` / `TTL`
- [ ] More data types (lists, hashes, sorted sets)
- [ ] Pub/sub, transactions, replication, snapshots