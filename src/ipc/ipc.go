package ipc

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
)

func SocketPath() string {
	// Prefer XDG_RUNTIME_DIR (per-user, tmpfs)
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		return filepath.Join(dir, "spotty-tray.sock")
	}
	// Fallback to /tmp with UID to avoid conflicts
	return fmt.Sprintf("/tmp/spotty-tray-%d.sock", os.Getuid())
}

// Server listens for commands from CLI instances.
type Server struct {
	listener net.Listener
	handler  func(cmd string) string
}

func NewServer(handler func(cmd string) string) (*Server, error) {
	sockPath := SocketPath()

	// Remove stale socket if exists
	os.Remove(sockPath)

	listener, err := net.Listen("unix", sockPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create socket: %w", err)
	}

	// Make socket accessible only to current user
	os.Chmod(sockPath, 0600)

	return &Server{
		listener: listener,
		handler:  handler,
	}, nil
}

// Run starts accepting connections. Blocks forever.
func (s *Server) Run() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			continue
		}
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	cmd, err := reader.ReadString('\n')
	if err != nil {
		return
	}

	cmd = strings.TrimSpace(cmd)
	response := s.handler(cmd)
	conn.Write([]byte(response + "\n"))
}

func (s *Server) Close() {
	s.listener.Close()
	os.Remove(SocketPath())
}

type Client struct{}

// NewClient creates a new IPC client.
func NewClient() *Client {
	return &Client{}
}

// IsServerRunning checks if a tray instance is running.
func (c *Client) IsServerRunning() bool {
	conn, err := net.Dial("unix", SocketPath())
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// Send sends a command to the running tray and returns the response.
func (c *Client) Send(cmd string) (string, error) {
	conn, err := net.Dial("unix", SocketPath())
	if err != nil {
		return "", fmt.Errorf("tray not running: %w", err)
	}
	defer conn.Close()

	// Send command
	_, err = conn.Write([]byte(cmd + "\n"))
	if err != nil {
		return "", err
	}

	// Read response
	reader := bufio.NewReader(conn)
	response, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(response), nil
}
