package storage

import "time"

type Engine interface {
	Get(key string) (value []byte, ok bool)
	Set(key string, value []byte)
	Del(key string) (deleted bool)
	Expire(key string, ttl time.Duration) (ok bool)
	Len() int
}
