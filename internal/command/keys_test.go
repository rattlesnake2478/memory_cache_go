package command_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rattlesnake2478/memory_cache_go/internal/command"
	"github.com/rattlesnake2478/memory_cache_go/internal/protocol/resp2"
	"github.com/rattlesnake2478/memory_cache_go/internal/storage"
)

type keysEngineStub struct {
	keys        [][]byte
	lastPattern []byte
	callCount   int
}

func (e *keysEngineStub) Get([]byte) ([]byte, bool) {
	return nil, false
}

func (e *keysEngineStub) Set([]byte, []byte) {}

func (e *keysEngineStub) Del(...[]byte) int {
	return 0
}

func (e *keysEngineStub) Expire([]byte, time.Duration) bool {
	return false
}

func (e *keysEngineStub) Exists(...[]byte) int {
	return 0
}

func (e *keysEngineStub) Persist([]byte) bool {
	return false
}

func (e *keysEngineStub) Ttl([]byte) (time.Duration, storage.ExpiryState) {
	return 0, storage.ExpiryMissing
}

func (e *keysEngineStub) Keys(pattern []byte) [][]byte {
	e.callCount++
	e.lastPattern = append(e.lastPattern[:0], pattern...)
	return e.keys
}

func (e *keysEngineStub) Len() int {
	return len(e.keys)
}

func TestKeysResponse(t *testing.T) {
	engine := &keysEngineStub{
		keys: [][]byte{
			[]byte("prefix:alpha"),
			[]byte{0x00, 0xFF},
		},
	}
	registry := command.New(engine)
	pattern := []byte("prefix:?*")

	got := registry.Dispatch("keys", [][]byte{pattern})
	items, ok := got.(resp2.ArrayValue)
	require.True(t, ok, "KEYS must return a RESP array")
	assert.Equal(t, 1, engine.callCount)
	assert.Equal(t, pattern, engine.lastPattern)
	assert.Equal(t, []resp2.Value{
		resp2.BulkString([]byte("prefix:alpha")),
		resp2.BulkString([]byte{0x00, 0xFF}),
	}, items.Items())
}

func TestKeysEmptyResponse(t *testing.T) {
	engine := &keysEngineStub{}
	registry := command.New(engine)

	got := registry.Dispatch("KEYS", [][]byte{[]byte("missing:*")})
	items, ok := got.(resp2.ArrayValue)
	require.True(t, ok, "KEYS must return a RESP array")
	assert.Empty(t, items.Items())
	assert.Equal(t, []byte("missing:*"), engine.lastPattern)
}

func TestKeysWrongArgs(t *testing.T) {
	engine := &keysEngineStub{}
	registry := command.New(engine)
	want := resp2.Error("ERR wrong number of arguments for 'keys' command")

	assert.Equal(t, want, registry.Dispatch("KEYS", nil))
	assert.Equal(t, want, registry.Dispatch("KEYS", [][]byte{[]byte("a"), []byte("b")}))
	assert.Zero(t, engine.callCount)
}
