// commands.go: one RESP command in, one RESP value out.
package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var errNotAnInteger = errors.New("value is not an integer or out of range")

func wrongArgs(cmd string) Value {
	return Value{typ: "error", str: fmt.Sprintf("ERR wrong number of arguments for '%s' command", strings.ToLower(cmd))}
}

// bulkArgs returns the arguments as strings, or false if any is not a bulk string.
func bulkArgs(args []Value) ([]string, bool) {
	out := make([]string, 0, len(args))
	for _, arg := range args {
		if arg.typ != "bulk" {
			return nil, false
		}
		out = append(out, arg.bulk)
	}
	return out, true
}

func execute(name string, rawArgs []Value) Value {
	cmd := strings.ToUpper(name)
	args, ok := bulkArgs(rawArgs)
	if !ok {
		return Value{typ: "error", str: "ERR protocol error: expected bulk arguments"}
	}

	switch cmd {
	case "PING":
		if len(args) == 1 {
			return Value{typ: "bulk", bulk: args[0]}
		}
		return Value{typ: "string", str: "PONG"}

	case "SET":
		if len(args) < 2 {
			return wrongArgs(cmd)
		}
		set(args[0], args[1])
		return Value{typ: "string", str: "OK"}

	case "GET":
		if len(args) != 1 {
			return wrongArgs(cmd)
		}
		value, found := get(args[0])
		if !found {
			return Value{typ: "null"}
		}
		return Value{typ: "bulk", bulk: value}

	case "DEL":
		if len(args) < 1 {
			return wrongArgs(cmd)
		}
		removed := 0
		for _, key := range args {
			if del(key) {
				removed++
			}
		}
		return Value{typ: "integer", num: removed}

	case "EXISTS":
		if len(args) < 1 {
			return wrongArgs(cmd)
		}
		found := 0
		for _, key := range args {
			if _, ok := get(key); ok {
				found++
			}
		}
		return Value{typ: "integer", num: found}

	case "INCR", "DECR":
		if len(args) != 1 {
			return wrongArgs(cmd)
		}
		delta := 1
		if cmd == "DECR" {
			delta = -1
		}
		value, err := incr(args[0], delta)
		if err != nil {
			return Value{typ: "error", str: "ERR value is not an integer or out of range"}
		}
		return Value{typ: "integer", num: value}

	case "EXPIRE":
		if len(args) != 2 {
			return wrongArgs(cmd)
		}
		seconds, err := strconv.Atoi(args[1])
		if err != nil {
			return Value{typ: "error", str: "ERR value is not an integer or out of range"}
		}
		if expire(args[0], seconds) {
			return Value{typ: "integer", num: 1}
		}
		return Value{typ: "integer", num: 0}

	case "TTL":
		if len(args) != 1 {
			return wrongArgs(cmd)
		}
		return Value{typ: "integer", num: ttl(args[0])}

	default:
		return Value{typ: "error", str: fmt.Sprintf("ERR unknown command '%s'", name)}
	}
}
