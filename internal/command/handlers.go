package command

import (
	"strconv"
	"time"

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
		key := string(args[0])
		res, ok := e.Get(key)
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
		key := string(args[0])
		value := args[1]
		e.Set(key, value)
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
		keys := make([]string, len(args))
		for idx, key := range args {
			keys[idx] = string(key)
		}
		return resp2.Integer(int64(e.Del(keys...)))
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
		key := string(args[0])
		value := string(args[1])
		ttl, err := strconv.ParseInt(value, 10, 32)
		if err != nil {
			return resp2.Error("ERR value is not an integer or out of range")
		}

		if ok := e.Expire(key, time.Second*time.Duration(ttl)); ok {
			return resp2.Integer(1)
		}
		return resp2.Integer(0)
	}
}
