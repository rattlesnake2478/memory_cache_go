package storage

import "time"

type Engine interface {
	Get(key []byte) (value []byte, ok bool)
	Set(key, value []byte)
	Del(keys ...[]byte) (deleted int)
	Expire(key []byte, ttl time.Duration) (ok bool)
	Len() int
}
