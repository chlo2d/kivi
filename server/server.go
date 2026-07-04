// Package server exposes kivi over TCP using a simple line-based text protocol.
//
// # Protocol format
//
// One command per line, terminated by newline (\n).
// The server reads a line, runs the command, writes one response line, then waits for the next.
//
//	Request:  COMMAND [arguments...]\n
//	Response: OK [value]\n   on success
//	          ERR message\n  on failure (bad command, wrong arg count, etc.)
//
// Commands:
//
//	GET <key>         -> OK <value>     (value is empty string if key does not exist)
//	SET <key> <value> -> OK
//	DEL <key>         -> OK
//	QUIT              -> (connection closes; no response sent)
//
// Examples (what you type in telnet, and what comes back):
//
//	GET name          ->  OK chloe
//	SET name chloe    ->  OK
//	DEL name          ->  OK
//	GET missing       ->  OK              (key not found = empty value, still OK)
//	BAD               ->  ERR unknown command: BAD
package server

import (
	"bufio"
	"chlo2d/kivi/storage"
	"fmt"
	"log"
	"net"
	"strings"
)

// Server listens for TCP connections and dispatches commands to Storage.
type Server struct {
	addr    string
	storage storage.Storage
}

// New creates a server that will listen on addr (e.g. ":6379") and use store for data.
func New(addr string, store storage.Storage) *Server {
	return &Server{addr: addr, storage: store}
}

// Run starts listening and blocks forever (or until Listen/Accept returns an error).
//
// Step 1 — net.Listen: open a TCP socket on the port and wait for clients to connect.
// Step 2 — accept loop: each new client gets its own goroutine so many clients can talk at once.
func (s *Server) Run() error {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", s.addr, err)
	}
	defer listener.Close()

	log.Printf("kivi listening on %s", s.addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			return fmt.Errorf("accept connection: %w", err)
		}

		// handleConnection runs in the background so the accept loop can take the next client.
		go s.handleConnection(conn)
	}
}

// handleConnection serves one client until they disconnect or send QUIT.
//
// bufio.Scanner reads until it sees \n, so partial TCP reads are handled for you.
// Each line is one command; we parse it, call storage, and write one response line back.
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	remote := conn.RemoteAddr().String()
	log.Printf("client connected: %s", remote)
	defer log.Printf("client disconnected: %s", remote)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if strings.EqualFold(line, "QUIT") {
			return
		}

		response := s.handleCommand(line)
		if _, err := fmt.Fprintln(conn, response); err != nil {
			log.Printf("write to %s: %v", remote, err)
			return
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("read from %s: %v", remote, err)
	}
}

// handleCommand parses one line and returns the response string (without trailing newline).
func (s *Server) handleCommand(line string) string {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return "ERR empty command"
	}

	cmd := strings.ToUpper(parts[0])

	switch cmd {
	case "GET":
		if len(parts) != 2 {
			return "ERR GET requires exactly one key"
		}
		value, err := s.storage.Get(parts[1])
		if err != nil {
			return fmt.Sprintf("ERR %v", err)
		}
		return "OK " + value

	case "SET":
		if len(parts) != 3 {
			return "ERR SET requires key and value"
		}
		if err := s.storage.Set(parts[1], parts[2]); err != nil {
			return fmt.Sprintf("ERR %v", err)
		}
		return "OK"

	case "DEL":
		if len(parts) != 2 {
			return "ERR DEL requires exactly one key"
		}
		if err := s.storage.Delete(parts[1]); err != nil {
			return fmt.Sprintf("ERR %v", err)
		}
		return "OK"

	default:
		return fmt.Sprintf("ERR unknown command: %s", parts[0])
	}
}
