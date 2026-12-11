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

## Architecture

TODO

## Protocol Implementation

TODO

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
