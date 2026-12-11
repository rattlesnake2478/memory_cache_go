package storage

import "time"

type ExpiryState uint8

const (
	ExpiryMissing ExpiryState = iota
	ExpiryPersistent
	ExpiryExpiring
)

type Engine interface {
	Get(key []byte) (value []byte, ok bool)
	Set(key, value []byte)
	Del(keys ...[]byte) (deleted int)
	Expire(key []byte, ttl time.Duration) (ok bool)
	Exists(keys ...[]byte) (count int)
	Persist(key []byte) (removed bool)
	Ttl(key []byte) (remaining time.Duration, state ExpiryState)
	Keys(pattern []byte) [][]byte
	Len() int
}
