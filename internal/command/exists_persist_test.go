package command_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/rattlesnake2478/memory_cache_go/internal/command"
	"github.com/rattlesnake2478/memory_cache_go/internal/protocol/resp2"
	"github.com/rattlesnake2478/memory_cache_go/internal/storage"
)

type existsPersistEngineStub struct {
	existsCount    int
	existsCalls    int
	lastExistsArgs [][]byte
	persistResult  bool
	persistCalls   int
	lastPersistKey []byte
}

func (e *existsPersistEngineStub) Get([]byte) ([]byte, bool) {
	return nil, false
}

func (e *existsPersistEngineStub) Set([]byte, []byte) {}

func (e *existsPersistEngineStub) Del(...[]byte) int {
	return 0
}

func (e *existsPersistEngineStub) Expire([]byte, time.Duration) bool {
	return false
}

func (e *existsPersistEngineStub) Exists(keys ...[]byte) int {
	e.existsCalls++
	e.lastExistsArgs = cloneByteSlices(keys)
	return e.existsCount
}

func (e *existsPersistEngineStub) Persist(key []byte) bool {
	e.persistCalls++
	e.lastPersistKey = append(e.lastPersistKey[:0], key...)
	return e.persistResult
}

func (e *existsPersistEngineStub) Ttl([]byte) (time.Duration, storage.ExpiryState) {
	return 0, storage.ExpiryMissing
}

func (e *existsPersistEngineStub) Keys([]byte) [][]byte {
	return nil
}

func (e *existsPersistEngineStub) Len() int {
	return 0
}

func cloneByteSlices(values [][]byte) [][]byte {
	cloned := make([][]byte, len(values))
	for i, value := range values {
		cloned[i] = append([]byte(nil), value...)
	}
	return cloned
}

func TestExistsResponse(t *testing.T) {
	engine := &existsPersistEngineStub{existsCount: 2}
	registry := command.New(engine)
	args := [][]byte{
		[]byte("alpha"),
		[]byte{0x00, 0xFF},
		[]byte("alpha"),
	}

	got := registry.Dispatch("exists", args)

	assert.Equal(t, resp2.Integer(2), got)
	assert.Equal(t, 1, engine.existsCalls)
	assert.Equal(t, args, engine.lastExistsArgs)
}

func TestExistsWrongArgs(t *testing.T) {
	engine := &existsPersistEngineStub{}
	registry := command.New(engine)

	got := registry.Dispatch("EXISTS", nil)

	assert.Equal(
		t,
		resp2.Error("ERR wrong number of arguments for 'exists' command"),
		got,
	)
	assert.Zero(t, engine.existsCalls)
}

func TestPersistResponse(t *testing.T) {
	tests := []struct {
		name   string
		result bool
		want   resp2.Value
	}{
		{name: "TTL removed", result: true, want: resp2.Integer(1)},
		{name: "nothing removed", result: false, want: resp2.Integer(0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := &existsPersistEngineStub{persistResult: tt.result}
			registry := command.New(engine)
			key := []byte{0x00, 0xFF, 'k'}

			got := registry.Dispatch("persist", [][]byte{key})

			assert.Equal(t, tt.want, got)
			assert.Equal(t, 1, engine.persistCalls)
			assert.Equal(t, key, engine.lastPersistKey)
		})
	}
}

func TestPersistWrongArgs(t *testing.T) {
	engine := &existsPersistEngineStub{}
	registry := command.New(engine)
	want := resp2.Error("ERR wrong number of arguments for 'persist' command")

	assert.Equal(t, want, registry.Dispatch("PERSIST", nil))
	assert.Equal(t, want, registry.Dispatch("PERSIST", [][]byte{[]byte("a"), []byte("b")}))
	assert.Zero(t, engine.persistCalls)
}
