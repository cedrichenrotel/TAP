*This project has been created as part of the 42 curriculum by cehenrot, matgiber.*

# TAP — A shared-world retro text adventure

## Description

TODO

## Instructions

TODO

## Server

The `cmd/server/` folder contains the game server. It lets players connect
and communicate with the game.

The server listens on TCP port `4242`. Each player who connects is handled
in its own goroutine, so several players can play at the same time.

To simulate a player before the clients exist, we can use `nc` (netcat), a
program available by default on Linux. It connects to the server on the
local machine (`localhost`):

```sh
go run ./cmd/server      # terminal 1: start the server
nc localhost 4242        # terminal 2: connect as a player
```

Commands available so far:

A player must first choose a name with `CONNECT`. Until then, only
`CONNECT` and `QUIT` are accepted.

| Command | Response |
|---|---|
| `CONNECT <name>` | `OK connected`, or `ERR 201 NAME_IN_USE` if a connected player already uses this name |
| `LOOK` | `OK` |
| `CHAT GLOBAL <message>` | `OK`, then `EVT GLOBAL CHAT <player> <message>` sent to every connected player |
| `QUIT` | `OK bye`, then the connection is closed |
| anything else | `ERR 403 UNKNOWN_COMMAND` |

## Architecture

The server code is split by topic:

- `cmd/server/main.go`: opens TCP port `4242` and accepts players in a loop.
  Each player is handled in its own goroutine (`go handleClient(conn)`), so
  the server never waits for one player before accepting the next one.
- `cmd/server/handler.go`: `handleClient` reads each line sent by a player
  (`bufio.Scanner`), splits it into words (`strings.Fields`) and chooses the
  command with a `switch` on the first word (inline handling for now).
  Empty lines are ignored.
- `cmd/server/client.go`: the list of connected players, stored in a shared
  map (`clients`: connection → player name). A player is added only after a
  successful `CONNECT`, so messages are only sent to identified players. Because several goroutines use this map at the same time,
  every access is protected by a mutex (`sync.Mutex`): `addClient`,
  `removeClient` and `broadcast` (send a message to every player).
- `internal/protocol/protocol.go`: every fixed protocol response (`OK ...`
  and `ERR ...`) is defined once as a constant, so a message is changed in
  only one place.

When a player leaves, `removeClient` runs before the connection is closed
(deferred calls run in reverse order), so no message is ever sent to a
closed connection.

## Protocol Implementation

The server follows RFC 42TAP (`rfc/protocol-rfc.html`). Error responses use
the RFC format `ERR <3-digit code> <MESSAGE>`.

The RFC does not define error codes for malformed commands or for a player
who is not identified yet, so we added our own codes, using numbers that the
RFC does not already use: `2xx` for identity errors (like `201 NAME_IN_USE`)
and `4xx` for other player errors (non-fatal).

| Code | Message | Meaning |
|---|---|---|
| `202` | `NAME_INVALID` | The name must be 3 to 15 characters long |
| `203` | `NOT_CONNECTED` | Command sent before `CONNECT` (only `CONNECT` and `QUIT` are allowed) |
| `204` | `ALREADY_CONNECTED` | `CONNECT` sent twice: a player cannot change name |
| `403` | `UNKNOWN_COMMAND` | The first word is not a known command |
| `407` | `INSUFFICIENT_COUNT_WORD` | Wrong number of words (e.g. `CHAT GLOBAL` with no message, or a name with a space) |
| `408` | `UNKNOWN_CHANNEL` | Unknown chat channel (only `GLOBAL` for now) |

Command names are case-insensitive, as required by the RFC (`look` = `LOOK`).
We also made the chat channel case-insensitive (`global` = `GLOBAL`); the
message itself is never changed.

## Definitions

- **Goroutine**: a function that runs at the same time as the rest of the
  program (a very light thread). Started with `go`:
  `go handleClient(conn)`.
- **Mutex**: a lock that lets only one goroutine at a time use shared data:
  `mu.Lock()` ... `mu.Unlock()`.
- **Map**: a "key → value" dictionary, used to store connected players:
  `var clients = make(map[net.Conn]bool)`.
- **defer**: runs a call when the function ends; several `defer` run in
  reverse order: `defer conn.Close()`.
- **Event (`EVT`)**: a message the server sends on its own, without a request
  from this player: `EVT GLOBAL CHAT alice hello`.

## Combat System

TODO

## Quest System

TODO

## World Design

TODO

## Server Logging

TODO

## Group Contributions

TODO

## Building and Running

TODO

## Testing

TODO

## Resources

TODO

### AI usage

We used Claude (Anthropic) as a **mentor**, not as a code generator.

- **Learning Go**: Claude explains each new notion (`net.Listen`, `Accept`,
  goroutines, `defer`, `bufio.Scanner`, exported names...) step by step, with
  simple analogies, one concept at a time.
- **Guidance, not solutions**: for each new function, Claude gives only the
  prototype (name, typed parameters, return type) and a numbered list of
  tasks. We write the code ourselves.
- **Checking understanding**: after each explanation, Claude asks a short
  question and we answer in our own words before moving on.
- **Debugging**: when the code does not compile or behaves unexpectedly,
  Claude points out where the error is and why, without fixing it for us.
- **Documentation**: Claude created the structure of this README from the
  subject requirements and translated our French text into English.

**How we interact with Claude:**

- Our working rules are written in a `CLAUDE.md` file (speak French, go
  slowly, short answers, one question at a time, never write the whole
  project at once).
- We work in French in the code editor. We ask questions when a notion is
  unclear, for example "What does `RemoteAddr` do?" or "Why do we use `nc`?".
- After writing a piece of code, we ask Claude to **check** it. Claude reads
  the file, verifies that it compiles and explains what is right or wrong.
- We paste compiler errors or terminal output, and Claude helps us
  understand them (for example `net.conn` vs `net.Conn`).
- Claude answers with a question to make us think (for example "Why does
  `nc` close right after connecting?"), and we reformulate in our own words.
- To prepare the evaluation, Claude can play the role of the evaluator and
  ask us questions one at a time.

The goal is to understand every line of the project, so that we can defend
and modify it during the peer evaluation.
