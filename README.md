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
- [Persistence](#persistence)
- [Differences from real Redis](#differences-from-real-redis)
- [Tests](#tests)
- [Project layout](#project-layout)
- [Roadmap](#roadmap)

## Features

- **Real protocol.** Speaks RESP2, so the stock `redis-cli` works against it.
- **Many clients at once,** one goroutine per connection.
- **No locks.** All data is owned by a single goroutine that clients send requests to.
- **Durable writes.** `SET` and `DEL` go to an append-only file and are replayed on
  startup, including repair of a file cut off by a crash.
- **Defensive parsing** and panic recovery, so bad input or a bug in a command does
  not take the server down.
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

Each client connection is read by its own goroutine, which parses the RESP bytes
into a command and sends it to a single owner goroutine. The owner runs the command
against the store (a Go map) and sends the reply back to that client, so no locks
are needed. The reasoning behind each design choice is in
[DECISIONS.md](DECISIONS.md).

## Persistence

Successful `SET` and `DEL` commands are appended to `appendonly.aof` before the
client gets its reply. On startup the file is replayed to rebuild the data. If the
last command was cut off by a crash, it is dropped and the file is trimmed. If the
file is damaged in the middle, the server refuses to start.

> [!WARNING]
> Writes are handed to the operating system before the reply is sent, so a crash of
> the server process does not lose acknowledged writes. The file is **not**
> explicitly `fsync`ed, so a power loss can still lose recent writes. An every-second
> `fsync` is the planned next step.

## Differences from real Redis

- RESP2 only. No inline (plain text) commands.
- `SET` has no options (`EX`, `NX`, ...).
- Stricter parsing: a bare `\n` instead of `\r\n` is rejected, and so are `*0` and
  `*-1`. The size caps are smaller.

More detail in [DECISIONS.md](DECISIONS.md).

## Tests

```bash
go test -race ./...
```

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