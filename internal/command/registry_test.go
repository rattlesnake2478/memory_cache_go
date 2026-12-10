package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rattlesnake2478/memory_cache_go/internal/command"
	"github.com/rattlesnake2478/memory_cache_go/internal/protocol/resp2"
	"github.com/rattlesnake2478/memory_cache_go/internal/storage/mapengine"
)

func newRegistry() *command.Registry {
	return command.New(mapengine.New())
}

func TestSetThenGet(t *testing.T) {
	r := newRegistry()

	resp := r.Dispatch("SET", [][]byte{[]byte("k"), []byte("v")})
	assert.Equal(t, resp2.SimpleString("OK"), resp)

	resp = r.Dispatch("GET", [][]byte{[]byte("k")})
	assert.Equal(t, resp2.BulkString([]byte("v")), resp)
}

func TestGetMissingReturnsNilBulk(t *testing.T) {
	r := newRegistry()

	resp := r.Dispatch("GET", [][]byte{[]byte("nope")})
	assert.Equal(t, resp2.BulkString(nil), resp)
}

func TestSetWrongArgs(t *testing.T) {
	r := newRegistry()

	resp := r.Dispatch("SET", [][]byte{[]byte("k")})
	assert.Equal(t, resp2.Error("ERR wrong number of arguments for 'set' command"), resp)
}

func TestGetWrongArgs(t *testing.T) {
	r := newRegistry()

	resp := r.Dispatch("GET", [][]byte{})
	assert.Equal(t, resp2.Error("ERR wrong number of arguments for 'get' command"), resp)
}

func TestDelWrongArgs(t *testing.T) {
	r := newRegistry()

	resp := r.Dispatch("DEL", [][]byte{})
	assert.Equal(t, resp2.Error("ERR wrong number of arguments for 'del' command"), resp)
}

func TestDel(t *testing.T) {
	r := newRegistry()
	r.Dispatch("SET", [][]byte{[]byte("k"), []byte("v")})

	assert.Equal(t, resp2.Integer(1), r.Dispatch("DEL", [][]byte{[]byte("k")}))
	assert.Equal(t, resp2.Integer(0), r.Dispatch("DEL", [][]byte{[]byte("k")}))
}

func TestDelMultipleKeys(t *testing.T) {
	r := newRegistry()
	for _, key := range []string{"a", "b", "keep"} {
		r.Dispatch("SET", [][]byte{[]byte(key), []byte("v")})
	}

	resp := r.Dispatch("DEL", [][]byte{
		[]byte("a"),
		[]byte("b"),
		[]byte("missing"),
	})

	assert.Equal(t, resp2.Integer(2), resp)
	assert.Equal(t, resp2.BulkString(nil), r.Dispatch("GET", [][]byte{[]byte("a")}))
	assert.Equal(t, resp2.BulkString(nil), r.Dispatch("GET", [][]byte{[]byte("b")}))
	assert.Equal(t, resp2.BulkString([]byte("v")), r.Dispatch("GET", [][]byte{[]byte("keep")}))
}

func TestDelDuplicateKeysCountedOnce(t *testing.T) {
	r := newRegistry()
	r.Dispatch("SET", [][]byte{[]byte("k"), []byte("v")})

	resp := r.Dispatch("DEL", [][]byte{[]byte("k"), []byte("k")})

	assert.Equal(t, resp2.Integer(1), resp)
	assert.Equal(t, resp2.BulkString(nil), r.Dispatch("GET", [][]byte{[]byte("k")}))
}

func TestExpire(t *testing.T) {
	r := newRegistry()
	r.Dispatch("SET", [][]byte{[]byte("k"), []byte("v")})

	assert.Equal(t, resp2.Integer(1), r.Dispatch("EXPIRE", [][]byte{[]byte("k"), []byte("10")}))
	assert.Equal(t, resp2.Integer(0), r.Dispatch("EXPIRE", [][]byte{[]byte("nope"), []byte("10")}))
}

func TestExpireNonPositiveDeletes(t *testing.T) {
	r := newRegistry()
	r.Dispatch("SET", [][]byte{[]byte("k"), []byte("v")})

	assert.Equal(t, resp2.Integer(1), r.Dispatch("EXPIRE", [][]byte{[]byte("k"), []byte("0")}))
	assert.Equal(t, resp2.BulkString(nil), r.Dispatch("GET", [][]byte{[]byte("k")}))
}

func TestExpireInvalidInteger(t *testing.T) {
	r := newRegistry()
	r.Dispatch("SET", [][]byte{[]byte("k"), []byte("v")})

	resp := r.Dispatch("EXPIRE", [][]byte{[]byte("k"), []byte("notanumber")})
	assert.Equal(t, resp2.Error("ERR value is not an integer or out of range"), resp)

	// Key must still exist after a failed EXPIRE.
	assert.Equal(t, resp2.BulkString([]byte("v")), r.Dispatch("GET", [][]byte{[]byte("k")}))
}

func TestExpireIntegerSyntaxAndRange(t *testing.T) {
	r := newRegistry()

	tests := []struct {
		name    string
		seconds []byte
		want    resp2.Value
	}{
		{
			name:    "plus sign",
			seconds: []byte("+10"),
			want:    resp2.Integer(1),
		},
		{
			name:    "max int32",
			seconds: []byte("2147483647"),
			want:    resp2.Integer(1),
		},
		{
			name:    "min int32",
			seconds: []byte("-2147483648"),
			want:    resp2.Integer(1),
		},
		{
			name:    "above max int32",
			seconds: []byte("2147483648"),
			want:    resp2.Error("ERR value is not an integer or out of range"),
		},
		{
			name:    "below min int32",
			seconds: []byte("-2147483649"),
			want:    resp2.Error("ERR value is not an integer or out of range"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r.Dispatch("SET", [][]byte{[]byte("k"), []byte("v")})
			got := r.Dispatch("EXPIRE", [][]byte{[]byte("k"), tt.seconds})
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestUnknownCommand(t *testing.T) {
	r := newRegistry()

	resp := r.Dispatch("FOO", [][]byte{})
	assert.Equal(t, resp2.Error("ERR unknown command 'FOO'"), resp)
}

func TestCommandCaseInsensitive(t *testing.T) {
	r := newRegistry()

	r.Dispatch("set", [][]byte{[]byte("k"), []byte("v")})
	resp := r.Dispatch("GeT", [][]byte{[]byte("k")})
	assert.Equal(t, resp2.BulkString([]byte("v")), resp)
}

func TestSetEmptyValue(t *testing.T) {
	r := newRegistry()

	resp := r.Dispatch("SET", [][]byte{[]byte("k"), []byte{}})
	assert.Equal(t, resp2.SimpleString("OK"), resp)

	got := r.Dispatch("GET", [][]byte{[]byte("k")})
	// Empty value must round-trip as an empty bulk, not as nil bulk.
	require.IsType(t, resp2.BulkString(nil), got)
	assert.Equal(t, resp2.BulkString([]byte{}), got)
}

func TestExpireOverflow(t *testing.T) {
	r := newRegistry()
	r.Dispatch("SET", [][]byte{[]byte("k"), []byte("v")})

	resp := r.Dispatch("EXPIRE", [][]byte{[]byte("k"), []byte("99999999999999999999")})
	assert.Equal(t, resp2.Error("ERR value is not an integer or out of range"), resp)
}
