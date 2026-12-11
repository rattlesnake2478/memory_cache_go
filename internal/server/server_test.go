package server_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rattlesnake2478/memory_cache_go/internal/command"
	"github.com/rattlesnake2478/memory_cache_go/internal/protocol/resp2"
	"github.com/rattlesnake2478/memory_cache_go/internal/server"
	"github.com/rattlesnake2478/memory_cache_go/internal/storage/mapengine"
)

// startServer launches a server on a random port and returns its address
// plus a shutdown function. Registers cleanup to stop the server.
func startServer(t *testing.T) (addr string) {
	t.Helper()

	srv := server.New(
		server.Config{Addr: "127.0.0.1:0"},
		command.New(mapengine.New()),
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	// Wait for the listener to bind.
	require.Eventually(t, func() bool {
		return srv.Addr() != nil
	}, time.Second, 5*time.Millisecond, "server did not bind in time")

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		require.NoError(t, srv.Shutdown(ctx))

		select {
		case err := <-errCh:
			require.NoError(t, err, "ListenAndServe should return nil on graceful shutdown")
		case <-time.After(time.Second):
			t.Fatal("server did not stop in time")
		}
	})

	return srv.Addr().String()
}

// dial opens a TCP connection and returns a RESP2 reader/writer pair.
func dial(t *testing.T, addr string) (net.Conn, *resp2.Reader, *resp2.Writer) {
	t.Helper()

	conn, err := net.Dial("tcp", addr)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	return conn, resp2.NewReader(conn), resp2.NewWriter(conn)
}

// send writes a command as RESP2 array of bulk strings.
func send(t *testing.T, w *resp2.Writer, cmd string, args ...string) {
	t.Helper()

	items := make([]resp2.Value, 0, len(args)+1)
	items = append(items, resp2.BulkString([]byte(cmd)))
	for _, a := range args {
		items = append(items, resp2.BulkString([]byte(a)))
	}
	require.NoError(t, w.WriteValue(resp2.Array(items)))
}

// recv reads one RESP2 value.
func recv(t *testing.T, r *resp2.Reader) resp2.Value {
	t.Helper()

	v, err := r.ReadValue()
	require.NoError(t, err)
	return v
}

// --- Tests ---

func TestSetGetRoundTrip(t *testing.T) {
	addr := startServer(t)
	_, r, w := dial(t, addr)

	send(t, w, "SET", "k", "v")
	assert.Equal(t, resp2.SimpleString("OK"), recv(t, r))

	send(t, w, "GET", "k")
	assert.Equal(t, resp2.BulkString([]byte("v")), recv(t, r))
}

func TestGetMissing(t *testing.T) {
	addr := startServer(t)
	_, r, w := dial(t, addr)

	send(t, w, "GET", "nope")
	assert.Equal(t, resp2.BulkString(nil), recv(t, r))
}

func TestDel(t *testing.T) {
	addr := startServer(t)
	_, r, w := dial(t, addr)

	send(t, w, "SET", "k", "v")
	_ = recv(t, r)

	send(t, w, "DEL", "k")
	assert.Equal(t, resp2.Integer(1), recv(t, r))

	send(t, w, "DEL", "k")
	assert.Equal(t, resp2.Integer(0), recv(t, r))
}

func TestDelMultipleOverWire(t *testing.T) {
	addr := startServer(t)
	_, r, w := dial(t, addr)

	for _, key := range []string{"a", "b", "keep"} {
		send(t, w, "SET", key, "v")
		assert.Equal(t, resp2.SimpleString("OK"), recv(t, r))
	}

	send(t, w, "DEL", "a", "b", "missing")
	assert.Equal(t, resp2.Integer(2), recv(t, r))

	send(t, w, "GET", "a")
	assert.Equal(t, resp2.BulkString(nil), recv(t, r))
	send(t, w, "GET", "b")
	assert.Equal(t, resp2.BulkString(nil), recv(t, r))
	send(t, w, "GET", "keep")
	assert.Equal(t, resp2.BulkString([]byte("v")), recv(t, r))
}

func TestTTLOverWire(t *testing.T) {
	addr := startServer(t)
	_, r, w := dial(t, addr)

	send(t, w, "TTL", "missing")
	assert.Equal(t, resp2.Integer(-2), recv(t, r))

	send(t, w, "SET", "k", "v")
	assert.Equal(t, resp2.SimpleString("OK"), recv(t, r))
	send(t, w, "TTL", "k")
	assert.Equal(t, resp2.Integer(-1), recv(t, r))

	send(t, w, "EXPIRE", "k", "10")
	assert.Equal(t, resp2.Integer(1), recv(t, r))
	send(t, w, "TTL", "k")
	ttl := recv(t, r)
	_, ok := ttl.(resp2.IntegerValue)
	require.True(t, ok, "TTL must return a RESP integer")
	assert.Contains(t, []resp2.Value{
		resp2.Integer(9),
		resp2.Integer(10),
	}, ttl)

	send(t, w, "EXPIRE", "k", "0")
	assert.Equal(t, resp2.Integer(1), recv(t, r))
	send(t, w, "TTL", "k")
	assert.Equal(t, resp2.Integer(-2), recv(t, r))
}

func TestKeysOverWire(t *testing.T) {
	addr := startServer(t)
	_, r, w := dial(t, addr)

	for _, key := range []string{"prefix:a", "prefix:b", "other"} {
		send(t, w, "SET", key, "v")
		assert.Equal(t, resp2.SimpleString("OK"), recv(t, r))
	}

	send(t, w, "KEYS", "prefix:*")
	got := recv(t, r)
	items, ok := got.(resp2.ArrayValue)
	require.True(t, ok, "KEYS must return a RESP array")
	assert.ElementsMatch(t, []resp2.Value{
		resp2.BulkString([]byte("prefix:a")),
		resp2.BulkString([]byte("prefix:b")),
	}, items.Items())

	send(t, w, "KEYS", "missing:*")
	got = recv(t, r)
	items, ok = got.(resp2.ArrayValue)
	require.True(t, ok, "KEYS must return an empty RESP array")
	assert.Empty(t, items.Items())
}

func TestExistsAndPersistOverWire(t *testing.T) {
	addr := startServer(t)
	_, r, w := dial(t, addr)

	for _, key := range []string{"a", "b"} {
		send(t, w, "SET", key, "v")
		assert.Equal(t, resp2.SimpleString("OK"), recv(t, r))
	}

	send(t, w, "EXISTS", "a", "missing", "a", "b")
	assert.Equal(t, resp2.Integer(3), recv(t, r))

	send(t, w, "PERSIST", "a")
	assert.Equal(t, resp2.Integer(0), recv(t, r))

	send(t, w, "EXPIRE", "a", "10")
	assert.Equal(t, resp2.Integer(1), recv(t, r))
	send(t, w, "PERSIST", "a")
	assert.Equal(t, resp2.Integer(1), recv(t, r))
	send(t, w, "TTL", "a")
	assert.Equal(t, resp2.Integer(-1), recv(t, r))
	send(t, w, "PERSIST", "a")
	assert.Equal(t, resp2.Integer(0), recv(t, r))
}

func TestPipelinedCommands(t *testing.T) {
	addr := startServer(t)
	conn, r, _ := dial(t, addr)

	// Write three commands back-to-back without reading responses.
	// This exercises the server's ability to buffer and process pipelined input.
	var b strings.Builder
	b.WriteString("*3\r\n$3\r\nSET\r\n$1\r\na\r\n$1\r\n1\r\n")
	b.WriteString("*3\r\n$3\r\nSET\r\n$1\r\nb\r\n$1\r\n2\r\n")
	b.WriteString("*2\r\n$3\r\nGET\r\n$1\r\na\r\n")
	_, err := conn.Write([]byte(b.String()))
	require.NoError(t, err)

	assert.Equal(t, resp2.SimpleString("OK"), recv(t, r))
	assert.Equal(t, resp2.SimpleString("OK"), recv(t, r))
	assert.Equal(t, resp2.BulkString([]byte("1")), recv(t, r))
}

func TestUnknownCommandOverWire(t *testing.T) {
	addr := startServer(t)
	_, r, w := dial(t, addr)

	send(t, w, "NOPE")
	v := recv(t, r)
	assert.Equal(t, resp2.Error("ERR unknown command 'NOPE'"), v)
}

func TestWrongArgCountOverWire(t *testing.T) {
	addr := startServer(t)
	_, r, w := dial(t, addr)

	send(t, w, "GET") // missing key
	v := recv(t, r)
	assert.Equal(t, resp2.Error("ERR wrong number of arguments for 'get' command"), v)
}

func TestProtocolErrorClosesConnection(t *testing.T) {
	addr := startServer(t)
	conn, r, _ := dial(t, addr)

	// Send a non-array value (a simple string) — not a valid command.
	_, err := conn.Write([]byte("+hello\r\n"))
	require.NoError(t, err)

	// Server should respond with a protocol error and close the connection.
	v := recv(t, r)
	errVal, ok := v.(resp2.ErrorValue)
	require.True(t, ok, "expected RESP error, got %T", v)
	assert.Contains(t, errVal.Message(), "Protocol error")

	// Next read should hit EOF (connection closed by server).
	_, err = r.ReadValue()
	assert.Error(t, err)
}

func TestConcurrentClients(t *testing.T) {
	addr := startServer(t)

	const clients = 8
	const opsPerClient = 50

	done := make(chan error, clients)
	for i := 0; i < clients; i++ {
		go func(id int) {
			defer func() { done <- nil }()

			conn, err := net.Dial("tcp", addr)
			if err != nil {
				done <- err
				return
			}
			defer conn.Close()

			r := resp2.NewReader(conn)
			w := resp2.NewWriter(conn)

			for j := 0; j < opsPerClient; j++ {
				key := fmt.Sprintf("k%d-%d", id, j)
				if err := w.WriteValue(resp2.Array([]resp2.Value{
					resp2.BulkString([]byte("SET")),
					resp2.BulkString([]byte(key)),
					resp2.BulkString([]byte("v")),
				})); err != nil {
					done <- err
					return
				}
				if _, err := r.ReadValue(); err != nil {
					done <- err
					return
				}
			}
		}(i)
	}

	for i := 0; i < clients; i++ {
		require.NoError(t, <-done)
	}
}

func TestGracefulShutdown(t *testing.T) {
	addr := startServer(t)
	_, r, w := dial(t, addr)

	send(t, w, "SET", "k", "v")
	_ = recv(t, r)

	// Shutdown is called by the cleanup function registered in startServer.
	// Just verify the connection still works right before shutdown.
	send(t, w, "GET", "k")
	assert.Equal(t, resp2.BulkString([]byte("v")), recv(t, r))
}

func TestListenAndServeReturnsNilOnShutdown(t *testing.T) {
	srv := server.New(
		server.Config{Addr: "127.0.0.1:0"},
		command.New(mapengine.New()),
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	require.Eventually(t, func() bool { return srv.Addr() != nil }, time.Second, 5*time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	require.NoError(t, srv.Shutdown(ctx))

	select {
	case err := <-errCh:
		assert.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("ListenAndServe did not return after Shutdown")
	}
}
