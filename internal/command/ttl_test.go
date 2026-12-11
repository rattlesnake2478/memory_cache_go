package command_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/rattlesnake2478/memory_cache_go/internal/command"
	"github.com/rattlesnake2478/memory_cache_go/internal/protocol/resp2"
	"github.com/rattlesnake2478/memory_cache_go/internal/storage"
)

type ttlEngineStub struct {
	remaining time.Duration
	state     storage.ExpiryState
}

func (e *ttlEngineStub) Get([]byte) ([]byte, bool) {
	return nil, false
}

func (e *ttlEngineStub) Set([]byte, []byte) {}

func (e *ttlEngineStub) Del(...[]byte) int {
	return 0
}

func (e *ttlEngineStub) Expire([]byte, time.Duration) bool {
	return false
}

func (e *ttlEngineStub) Exists(...[]byte) int {
	return 0
}

func (e *ttlEngineStub) Persist([]byte) bool {
	return false
}

func (e *ttlEngineStub) Ttl([]byte) (time.Duration, storage.ExpiryState) {
	return e.remaining, e.state
}

func (e *ttlEngineStub) Keys([]byte) [][]byte {
	return nil
}

func (e *ttlEngineStub) Len() int {
	return 0
}

func TestTTLResponse(t *testing.T) {
	tests := []struct {
		name      string
		remaining time.Duration
		state     storage.ExpiryState
		want      resp2.Value
	}{
		{
			name:  "missing",
			state: storage.ExpiryMissing,
			want:  resp2.Integer(-2),
		},
		{
			name:  "persistent",
			state: storage.ExpiryPersistent,
			want:  resp2.Integer(-1),
		},
		{
			name:      "whole seconds",
			remaining: 10 * time.Second,
			state:     storage.ExpiryExpiring,
			want:      resp2.Integer(10),
		},
		{
			name:      "rounds down subsecond remainder",
			remaining: 1500 * time.Millisecond,
			state:     storage.ExpiryExpiring,
			want:      resp2.Integer(1),
		},
		{
			name:      "less than one second",
			remaining: 500 * time.Millisecond,
			state:     storage.ExpiryExpiring,
			want:      resp2.Integer(0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := command.New(&ttlEngineStub{
				remaining: tt.remaining,
				state:     tt.state,
			})

			got := registry.Dispatch("ttl", [][]byte{[]byte("k")})
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTTLWrongArgs(t *testing.T) {
	registry := command.New(&ttlEngineStub{})

	assert.Equal(
		t,
		resp2.Error("ERR wrong number of arguments for 'ttl' command"),
		registry.Dispatch("TTL", nil),
	)
	assert.Equal(
		t,
		resp2.Error("ERR wrong number of arguments for 'ttl' command"),
		registry.Dispatch("TTL", [][]byte{[]byte("a"), []byte("b")}),
	)
}
