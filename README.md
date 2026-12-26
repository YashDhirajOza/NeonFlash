# NeonFlash: a small Redis server written in Go

<p align="center"><img src="docs/banner.svg" alt="NeonFlash: a tiny Redis you can read in one sitting" width="100%"></p>

Redis looks like magic until you write one. This is a working Redis-style server in two Go files. Read it with one cup of chai.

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

That is the RESP protocol. `resp.go` reads and writes it, and `main.go` keeps a map of keys and values. Real Redis clients connect without noticing the difference.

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
127.0.0.1:6379> DEL city
(error) ERR unknown command 'DEL'
```

> [!IMPORTANT]
> NeonFlash uses port 6379, the same as real Redis. If Redis is already running, stop it first. Otherwise your commands go to the real one.

## Under the glow

- **One goroutine per client.** Many people can connect at once.
- **A read-write lock.** Readers do not block each other, only writers do.
- **Memory only.** Turn it off and everything is gone, like a real neon sign.
- **Quick enough.** In a small local test, one client made about 43,000 `SET` round trips a second.

## Level up

| Level | Add | You will learn |
|---|---|---|
| 1 | `DEL`, `EXISTS` | How commands are dispatched |
| 2 | `INCR` | Why the lock matters |
| 3 | `EXPIRE`, `TTL` | Timers and lazy deletion |
| 4 | Append every write to a file | How databases survive a crash |
| 5 | `HSET`, `LPUSH` | Values that are more than strings |

MIT licensed. Made by [Yash Oza](https://yash-oza.vercel.app). [Project page](https://yash-oza.vercel.app/projects/neonflash/).
