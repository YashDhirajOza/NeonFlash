# NeonFlash: a small Redis server written in Go

<p align="center"><img src="docs/demo.webp" alt="A session against the running server: SET, GET, EXPIRE, TTL, INCR and DEL, with the replies" width="100%"></p>

Redis looks like magic until you write one. This is a working Redis-style server in four small Go files. Read it with one cup of chai.

## The secret: Redis speaks plain text

When you type `SET city Ahmedabad`, this travels over the wire:

```text
*3            three parts are coming
$3            the first is 3 letters long
SET
$4            the next is 4
city
$9            the last is 9
Ahmedabad
```

And back comes:

```text
+OK
```

That is the RESP protocol. `resp.go` reads and writes it, and `store.go` keeps a map of keys and values. Real Redis clients connect without noticing the difference.

## Talk to it

```bash
go run .
```

In a second terminal:

```text
$ redis-cli
127.0.0.1:6379> PING
PONG
127.0.0.1:6379> SET city Ahmedabad
OK
127.0.0.1:6379> GET city
"Ahmedabad"
127.0.0.1:6379> GET atlantis
(nil)
127.0.0.1:6379> INCR hits
(integer) 1
127.0.0.1:6379> EXPIRE city 60
(integer) 1
127.0.0.1:6379> TTL city
(integer) 60
127.0.0.1:6379> DEL city
(integer) 1
```

## The commands

| Command | Does | Answers |
|---|---|---|
| `PING [text]` | Is it alive | `PONG`, or your text |
| `SET key value` | Stores | `OK` |
| `GET key` | Reads | the value, or `(nil)` |
| `DEL key [key ...]` | Deletes | how many were there |
| `EXISTS key [key ...]` | Counts | how many are there |
| `INCR key` / `DECR key` | Counts up or down, under one lock | the new number |
| `EXPIRE key seconds` | Sets a time to live | `1`, or `0` if no such key |
| `TTL key` | Seconds left | the seconds, `-1` with no expiry, `-2` with no key |

An expired key is dropped when something next reads it, the way Redis does it.

> [!IMPORTANT]
> NeonFlash uses port 6379, the same as real Redis. If Redis is already running, your commands
> would go to the real one, so take another port:
>
> ```bash
> NEONFLASH_PORT=6380 go run .
> redis-cli -p 6380 ping
> ```

## Under the glow

- **One goroutine per client.** Many people can connect at once.
- **A read-write lock.** Readers do not block each other, only writers do.
- **Memory only.** Turn it off and everything is gone, like a real neon sign.
- **Quick enough.** In a small local test, one client made about 43,000 `SET` round trips a second.
- **Tested.** `go test ./...` covers the commands, the expiry rules and 1,000 increments from 50 goroutines at once.

## Level up

| Level | Add | You will learn |
|---|---|---|
| ~~1~~ | ~~`DEL`, `EXISTS`~~ | done: see `commands.go` |
| ~~2~~ | ~~`INCR`~~ | done: one write lock around read-add-write |
| ~~3~~ | ~~`EXPIRE`, `TTL`~~ | done: an expiry on each entry, checked on read |
| 4 | Append every write to a file | How databases survive a crash |
| 5 | `HSET`, `LPUSH` | Values that are more than strings |

The files: `resp.go` speaks the protocol, `store.go` keeps the keys, `commands.go` turns one
command into one answer, and `main.go` is the socket loop.

MIT licensed. Made by [Yash Oza](https://yash-oza.vercel.app). [Project page](https://yash-oza.vercel.app/projects/neonflash/).
