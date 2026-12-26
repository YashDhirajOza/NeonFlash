// store.go: the keys, their values and their expiry.
package main

import (
	"strconv"
	"sync"
	"time"
)

type entry struct {
	value     string
	expiresAt time.Time // zero means the key never expires
}

var (
	store = make(map[string]entry)
	mu    sync.RWMutex
)

func (e entry) expired(now time.Time) bool {
	return !e.expiresAt.IsZero() && now.After(e.expiresAt)
}

// get reads a key and drops it if its time has passed, the way Redis does on access.
func get(key string) (string, bool) {
	now := time.Now()

	mu.RLock()
	e, ok := store[key]
	mu.RUnlock()
	if !ok {
		return "", false
	}
	if !e.expired(now) {
		return e.value, true
	}

	mu.Lock()
	if current, still := store[key]; still && current.expired(now) {
		delete(store, key)
	}
	mu.Unlock()
	return "", false
}

func set(key, value string) {
	mu.Lock()
	store[key] = entry{value: value}
	mu.Unlock()
}

func del(key string) bool {
	mu.Lock()
	defer mu.Unlock()
	e, ok := store[key]
	if !ok || e.expired(time.Now()) {
		delete(store, key)
		return false
	}
	delete(store, key)
	return true
}

// incr adds delta to a key under one lock, so two clients cannot lose an increment.
func incr(key string, delta int) (int, error) {
	mu.Lock()
	defer mu.Unlock()

	current := 0
	if e, ok := store[key]; ok && !e.expired(time.Now()) {
		parsed, err := strconv.Atoi(e.value)
		if err != nil {
			return 0, errNotAnInteger
		}
		current = parsed
	}
	current += delta
	expiry := time.Time{}
	if e, ok := store[key]; ok {
		expiry = e.expiresAt // INCR keeps the key's time to live
	}
	store[key] = entry{value: strconv.Itoa(current), expiresAt: expiry}
	return current, nil
}

func expire(key string, seconds int) bool {
	mu.Lock()
	defer mu.Unlock()
	e, ok := store[key]
	if !ok || e.expired(time.Now()) {
		return false
	}
	if seconds <= 0 {
		delete(store, key)
		return true
	}
	e.expiresAt = time.Now().Add(time.Duration(seconds) * time.Second)
	store[key] = e
	return true
}

// ttl answers in Redis terms: -2 no such key, -1 no expiry, otherwise seconds left.
func ttl(key string) int {
	now := time.Now()

	mu.RLock()
	e, ok := store[key]
	mu.RUnlock()

	if !ok || e.expired(now) {
		return -2
	}
	if e.expiresAt.IsZero() {
		return -1
	}
	remaining := e.expiresAt.Sub(now)
	seconds := int(remaining / time.Second)
	if remaining%time.Second > 0 {
		seconds++ // Redis rounds up, so a key with 900ms left reports 1
	}
	return seconds
}
