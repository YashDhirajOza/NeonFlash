// main.go
package main

import (
	"log"
	"net"
	"os"
)

func main() {
	// Real Redis also takes 6379, so allow another port without editing the code.
	address := ":6379"
	if port := os.Getenv("NEONFLASH_PORT"); port != "" {
		address = ":" + port
	}
	log.Printf("Listening on port %s", address)

	l, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("listen error: %v", err)
	}
	defer l.Close()

	for {
		conn, err := l.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()
	log.Printf("client connected: %s", conn.RemoteAddr())

	resp := NewResp(conn)
	writer := NewWriter(conn)

	for {
		value, err := resp.Read()
		if err != nil {
			log.Printf("read error from %s: %v", conn.RemoteAddr(), err)
			return
		}

		// Expect an ARRAY of BULKs for every Redis command
		if value.typ != "array" {
			writer.Write(Value{typ: "error", str: "ERR protocol error: expected array"})
			continue
		}

		// Log the raw parsed command
		log.Printf("command: %#v", value.array)

		// At least one element (the command name) is required
		if len(value.array) < 1 || value.array[0].typ != "bulk" {
			writer.Write(Value{typ: "error", str: "ERR protocol error: bad command format"})
			continue
		}

		writer.Write(execute(value.array[0].bulk, value.array[1:]))
	}
}
