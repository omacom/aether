package ipc

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

// Dispatcher handles IPC commands by the running application.
type Dispatcher interface {
	HandleIPC(req Request) Response
}

// Server listens on a Unix domain socket for IPC commands.
type Server struct {
	listener net.Listener
	sockPath string
	disp     Dispatcher
	done     chan struct{}
	wg       sync.WaitGroup
}

// NewServer creates and starts an IPC server on the given socket path.
func NewServer(sockPath string, disp Dispatcher) (*Server, error) {
	if err := cleanStaleSocket(sockPath); err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(sockPath), 0700); err != nil {
		return nil, fmt.Errorf("ipc: mkdir: %w", err)
	}

	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		return nil, fmt.Errorf("ipc: listen: %w", err)
	}

	if err := os.Chmod(sockPath, 0600); err != nil {
		ln.Close()
		os.Remove(sockPath)
		return nil, fmt.Errorf("ipc: chmod: %w", err)
	}

	// An earlier version keeps a PID file next to the socket. Nothing reads it.
	os.Remove(sockPath + ".pid")

	s := &Server{
		listener: ln,
		sockPath: sockPath,
		disp:     disp,
		done:     make(chan struct{}),
	}
	s.wg.Add(1)
	go s.acceptLoop()

	log.Printf("IPC server listening on %s", sockPath)
	return s, nil
}

// Close shuts down the IPC server and cleans up socket files.
func (s *Server) Close() error {
	close(s.done)
	err := s.listener.Close()
	s.wg.Wait()
	os.Remove(s.sockPath)
	return err
}

func (s *Server) acceptLoop() {
	defer s.wg.Done()
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.done:
				return
			default:
				time.Sleep(100 * time.Millisecond)
				continue
			}
		}
		s.wg.Add(1)
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(30 * time.Second))
	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var req Request
		if err := json.Unmarshal(line, &req); err != nil {
			writeResponse(conn, Response{OK: false, Error: "invalid JSON: " + err.Error()})
			continue
		}

		resp := s.disp.HandleIPC(req)
		writeResponse(conn, resp)
	}
}

func writeResponse(conn net.Conn, resp Response) {
	data, err := json.Marshal(resp)
	if err != nil {
		data = []byte(`{"ok":false,"error":"marshal error"}`)
	}
	data = append(data, '\n')
	conn.Write(data)
}

// cleanStaleSocket removes a leftover socket from a crashed instance. Only a
// connection shows if a server is alive. After a crash, another process can get
// the process ID of the old server.
func cleanStaleSocket(sockPath string) error {
	conn, err := net.DialTimeout("unix", sockPath, 500*time.Millisecond)
	switch {
	case err == nil:
		conn.Close()
		return errors.New("ipc: aether is already running")
	case errors.Is(err, fs.ErrNotExist):
		return nil
	// No server listens, or the socket belongs to another user, such as root.
	case errors.Is(err, syscall.ECONNREFUSED), errors.Is(err, fs.ErrPermission):
		os.Remove(sockPath)
		return nil
	}
	// A busy server can fail the connection, so keep its socket.
	return fmt.Errorf("ipc: examine %s: %w", sockPath, err)
}
