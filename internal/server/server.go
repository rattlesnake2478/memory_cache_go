package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"

	"github.com/rattlesnake2478/memory_cache_go/internal/command"
	"github.com/rattlesnake2478/memory_cache_go/internal/protocol/resp2"
)

// Config holds server configuration.
type Config struct {
	Addr string // TCP address, e.g. "127.0.0.1:6379"
}

// Server accepts TCP connections, parses RESP2 commands, and dispatches
// them to the command registry.
type Server struct {
	listener net.Listener
	addr     net.Addr
	ctx      context.Context
	reg      *command.Registry
	logger   *slog.Logger
	cancel   context.CancelFunc
	cfg      Config
	wg       sync.WaitGroup
	once     sync.Once
	mu       sync.Mutex
}

// New creates a server. It does not bind the listener yet — that happens
// in ListenAndServe so callers can detect bind errors there.
func New(cfg Config, reg *command.Registry, logger *slog.Logger) *Server {
	ctx, cancel := context.WithCancel(context.Background())
	return &Server{
		cfg:    cfg,
		reg:    reg,
		logger: logger,
		ctx:    ctx,
		cancel: cancel,
	}
}

// ListenAndServe binds cfg.Addr and serves until Shutdown is called or
// the listener fails. Returns nil on graceful shutdown, or the listener
// error otherwise.
func (s *Server) ListenAndServe() error {
	ln, err := net.Listen("tcp", s.cfg.Addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", s.cfg.Addr, err)
	}

	s.mu.Lock()
	s.listener = ln
	s.addr = ln.Addr()
	s.mu.Unlock()

	// Handle Shutdown-before-Serve: if Shutdown already ran, close
	// immediately instead of blocking on Accept.
	select {
	case <-s.ctx.Done():
		_ = ln.Close()
		return nil
	default:
	}

	s.logger.Info("server listening", "addr", ln.Addr().String())

	for {
		conn, err := ln.Accept()
		if err != nil {
			// Listener closed by Shutdown — this is the normal exit path.
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return fmt.Errorf("accept: %w", err)
		}

		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			s.handleConn(conn)
		}()
	}
}

// Addr returns the actual listen address. Useful when Config.Addr uses
// port 0 (tests). Returns nil before ListenAndServe has bound.
func (s *Server) Addr() net.Addr {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.addr
}

// Shutdown stops accepting new connections, closes the listener, and
// waits for active connection handlers to finish, or until ctx is done.
func (s *Server) Shutdown(ctx context.Context) error {
	var err error
	s.once.Do(func() {
		s.logger.Info("shutting down")

		// 1. Stop accepting new connections.
		s.mu.Lock()
		ln := s.listener
		s.mu.Unlock()
		if ln != nil {
			if closeErr := ln.Close(); closeErr != nil && !errors.Is(closeErr, net.ErrClosed) {
				err = fmt.Errorf("close listener: %w", closeErr)
			}
		}

		// 2. Signal all connection handlers to stop.
		s.cancel()

		// 3. Wait for handlers to finish, or ctx timeout.
		done := make(chan struct{})
		go func() {
			s.wg.Wait()
			close(done)
		}()

		select {
		case <-done:
			s.logger.Info("shutdown complete")
		case <-ctx.Done():
			err = ctx.Err()
		}
	})
	return err
}

// handleConn serves a single client connection until EOF or error.
func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()

	log := s.logger.With("remote", conn.RemoteAddr().String())
	log.Debug("connection accepted")
	defer log.Debug("connection closed")

	// Watchdog: close conn when server shuts down.
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		select {
		case <-s.ctx.Done():
			conn.Close()
		case <-stop:
		}
	}()

	reader := resp2.NewReader(conn)
	writer := resp2.NewWriter(conn)

	for {
		v, err := reader.ReadValue()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return // client closed cleanly
			}
			if errors.Is(err, net.ErrClosed) {
				return // shutdown closed the conn
			}
			log.Warn("read error", "err", err)
			return
		}

		cmd, args, errVal := toCommand(v)
		if errVal != nil {
			// Protocol error: send error and close (stream may be desynced).
			_ = writer.WriteValue(errVal)
			return
		}

		result := s.reg.Dispatch(cmd, args)
		if err := writer.WriteValue(result); err != nil {
			log.Warn("write error", "err", err)
			return
		}
	}
}

// toCommand converts a RESP2 value into (name, args) or returns a RESP
// error suitable for sending back to the client.
func toCommand(v resp2.Value) (cmd string, args [][]byte, errVal resp2.Value) {
	arr, ok := v.(resp2.ArrayValue)
	if !ok {
		return "", nil, resp2.Error("ERR Protocol error: expected array")
	}
	if len(arr.Items()) == 0 {
		return "", nil, resp2.Error("ERR Protocol error: empty command")
	}
	first, ok := arr.Items()[0].(resp2.BulkStringValue)
	if !ok {
		return "", nil, resp2.Error("ERR Protocol error: command name must be a bulk string")
	}
	args = make([][]byte, 0, len(arr.Items())-1)
	for _, item := range arr.Items()[1:] {
		bs, ok := item.(resp2.BulkStringValue)
		if !ok {
			return "", nil, resp2.Error("ERR Protocol error: argument must be a bulk string")
		}
		args = append(args, bs.Bytes())
	}
	return string(first.Bytes()), args, nil
}
