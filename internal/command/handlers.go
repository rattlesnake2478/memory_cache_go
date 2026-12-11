package command

import (
	"time"

	"github.com/rattlesnake2478/memory_cache_go/internal/intparse"
	"github.com/rattlesnake2478/memory_cache_go/internal/protocol/resp2"
	"github.com/rattlesnake2478/memory_cache_go/internal/storage"
)

// GET key
// → bulk string, or nil bulk if absent
func handleGet(e storage.Engine) Handler {
	return func(args [][]byte) resp2.Value {
		if len(args) != 1 {
			return resp2.Error("ERR wrong number of arguments for 'get' command")
		}
		res, ok := e.Get(args[0])
		if !ok {
			return resp2.BulkString(nil)
		}
		return resp2.BulkString(res)
	}
}

// SET key value
// → +OK
func handleSet(e storage.Engine) Handler {
	return func(args [][]byte) resp2.Value {
		if len(args) != 2 {
			return resp2.Error("ERR wrong number of arguments for 'set' command")
		}
		e.Set(args[0], args[1])
		return resp2.SimpleString("OK")
	}
}

// DEL key
// → integer 1 if deleted, 0 otherwise
func handleDel(e storage.Engine) Handler {
	return func(args [][]byte) resp2.Value {
		if len(args) < 1 {
			return resp2.Error("ERR wrong number of arguments for 'del' command")
		}
		return resp2.Integer(int64(e.Del(args...)))
	}
}

// EXPIRE key seconds
// → integer 1 if TTL set (or key deleted for seconds <= 0), 0 if key absent
// → RESP error if seconds is not a valid integer
func handleExpire(e storage.Engine) Handler {
	return func(args [][]byte) resp2.Value {
		if len(args) != 2 {
			return resp2.Error("ERR wrong number of arguments for 'expire' command")
		}
		ttl, err := intparse.ParseInt32(args[1])
		if err != nil {
			return resp2.Error("ERR value is not an integer or out of range")
		}

		if ok := e.Expire(args[0], time.Second*time.Duration(ttl)); ok {
			return resp2.Integer(1)
		}
		return resp2.Integer(0)
	}
}

// EXISTS key [key ...]
// → integer count of existing keys
func handleExists(e storage.Engine) Handler {
	return func(args [][]byte) resp2.Value {
		if len(args) < 1 {
			return resp2.Error("ERR wrong number of arguments for 'exists' command")
		}
		return resp2.Integer(int64(e.Exists(args...)))
	}
}

// PERSIST key
// → integer 1 if TTL was removed, 0 otherwise
func handlePersist(e storage.Engine) Handler {
	return func(args [][]byte) resp2.Value {
		if len(args) != 1 {
			return resp2.Error("ERR wrong number of arguments for 'persist' command")
		}
		if ok := e.Persist(args[0]); ok {
			return resp2.Integer(1)
		}
		return resp2.Integer(0)
	}
}

// TTL key seconds
// → integer -2 if key is expired or not exists
// → integer -1 if key is persistent
// → integer - seconds value of key expiration
func handleTTL(e storage.Engine) Handler {
	return func(args [][]byte) resp2.Value {
		if len(args) != 1 {
			return resp2.Error("ERR wrong number of arguments for 'ttl' command")
		}

		remaining, state := e.Ttl(args[0])

		switch state {
		case storage.ExpiryMissing:
			return resp2.Integer(-2)
		case storage.ExpiryPersistent:
			return resp2.Integer(-1)
		default:
			return resp2.Integer(int64(remaining / time.Second))
		}
	}
}

// KEYS pattern
// → array of keys matching the pattern
func handleKeys(e storage.Engine) Handler {
	return func(args [][]byte) resp2.Value {
		if len(args) != 1 {
			return resp2.Error("ERR wrong number of arguments for 'keys' command")
		}
		result := e.Keys(args[0])
		vals := make([]resp2.Value, len(result))
		for idx, val := range result {
			vals[idx] = resp2.BulkString(val)
		}

		return resp2.Array(vals)

	}
}
