package main

import (
	"testing"
	"time"
)

func reset() {
	mu.Lock()
	store = make(map[string]entry)
	mu.Unlock()
}

func run(t *testing.T, name string, args ...string) Value {
	t.Helper()
	values := make([]Value, 0, len(args))
	for _, arg := range args {
		values = append(values, Value{typ: "bulk", bulk: arg})
	}
	return execute(name, values)
}

func TestSetGetDelete(t *testing.T) {
	reset()

	if got := run(t, "SET", "city", "Ahmedabad"); got.str != "OK" {
		t.Fatalf("SET returned %+v", got)
	}
	if got := run(t, "GET", "city"); got.bulk != "Ahmedabad" {
		t.Fatalf("GET returned %+v", got)
	}
	if got := run(t, "GET", "atlantis"); got.typ != "null" {
		t.Fatalf("GET of a missing key returned %+v", got)
	}
	if got := run(t, "EXISTS", "city", "atlantis"); got.num != 1 {
		t.Fatalf("EXISTS counted %d, want 1", got.num)
	}
	if got := run(t, "DEL", "city", "atlantis"); got.num != 1 {
		t.Fatalf("DEL removed %d, want 1", got.num)
	}
	if got := run(t, "GET", "city"); got.typ != "null" {
		t.Fatalf("key survived DEL: %+v", got)
	}
}

func TestIncrement(t *testing.T) {
	reset()

	if got := run(t, "INCR", "hits"); got.num != 1 {
		t.Fatalf("INCR on a new key gave %d, want 1", got.num)
	}
	run(t, "INCR", "hits")
	if got := run(t, "DECR", "hits"); got.num != 1 {
		t.Fatalf("DECR gave %d, want 1", got.num)
	}
	run(t, "SET", "name", "yash")
	if got := run(t, "INCR", "name"); got.typ != "error" {
		t.Fatalf("INCR on text should fail, got %+v", got)
	}
}

func TestExpiry(t *testing.T) {
	reset()

	if got := run(t, "TTL", "missing"); got.num != -2 {
		t.Fatalf("TTL of a missing key gave %d, want -2", got.num)
	}
	run(t, "SET", "city", "Ahmedabad")
	if got := run(t, "TTL", "city"); got.num != -1 {
		t.Fatalf("TTL without an expiry gave %d, want -1", got.num)
	}
	if got := run(t, "EXPIRE", "city", "60"); got.num != 1 {
		t.Fatalf("EXPIRE returned %d, want 1", got.num)
	}
	if got := run(t, "TTL", "city"); got.num != 60 {
		t.Fatalf("TTL gave %d, want 60", got.num)
	}
	if got := run(t, "EXPIRE", "missing", "60"); got.num != 0 {
		t.Fatalf("EXPIRE on a missing key returned %d, want 0", got.num)
	}

	// A key whose time has passed is gone on the next read.
	mu.Lock()
	store["city"] = entry{value: "Ahmedabad", expiresAt: time.Now().Add(-time.Second)}
	mu.Unlock()
	if got := run(t, "GET", "city"); got.typ != "null" {
		t.Fatalf("expired key still readable: %+v", got)
	}
	if got := run(t, "TTL", "city"); got.num != -2 {
		t.Fatalf("TTL of an expired key gave %d, want -2", got.num)
	}
}

func TestIncrementIsAtomic(t *testing.T) {
	reset()

	done := make(chan struct{})
	for i := 0; i < 50; i++ {
		go func() {
			for j := 0; j < 20; j++ {
				run(t, "INCR", "counter")
			}
			done <- struct{}{}
		}()
	}
	for i := 0; i < 50; i++ {
		<-done
	}
	if got := run(t, "GET", "counter"); got.bulk != "1000" {
		t.Fatalf("counter is %q after 1000 increments, want 1000", got.bulk)
	}
}

func TestIntegerMarshalling(t *testing.T) {
	if got := string(Value{typ: "integer", num: 42}.Marshal()); got != ":42\r\n" {
		t.Fatalf("integer marshalled as %q", got)
	}
}
