package mapengine

import (
	"testing"
	"time"
)

// FuzzSetGetInvariant: we should get the same as saved
func FuzzSetGetInvariant(f *testing.F) {
	f.Add("key", []byte("value"))
	f.Add("", []byte{})
	f.Add("ключ", []byte{0x00, 0xFF, 0x7F})
	f.Add("k", make([]byte, 1024))

	f.Fuzz(func(t *testing.T, key string, value []byte) {
		e := New()
		e.Set(key, value)

		got, ok := e.Get(key)
		if !ok {
			t.Fatalf("key %q lost after Set", key)
		}
		if string(got) != string(value) {
			t.Fatalf("value mismatch for key %q", key)
		}
	})
}

// FuzzSetCopiesInput: input slice mutaion should not touch the data
func FuzzSetCopiesInput(f *testing.F) {
	f.Add([]byte("abc"))
	f.Add([]byte{})
	f.Add(make([]byte, 128))

	f.Fuzz(func(t *testing.T, value []byte) {
		e := New()
		orig := make([]byte, len(value))
		copy(orig, value)

		e.Set("k", value)
		for i := range value {
			value[i] ^= 0xFF // мутируем
		}

		got, _ := e.Get("k")
		if string(got) != string(orig) {
			t.Fatalf("stored value mutated through caller's slice")
		}
	})
}

// FuzzGetCopiesOutput: returned slice mutation should not touche the value
func FuzzGetCopiesOutput(f *testing.F) {
	f.Add([]byte("abc"))
	f.Add([]byte{1, 2, 3})
	f.Add(make([]byte, 64))

	f.Fuzz(func(t *testing.T, value []byte) {
		e := New()
		orig := make([]byte, len(value))
		copy(orig, value)

		e.Set("k", value)
		got, _ := e.Get("k")
		for i := range got {
			got[i] ^= 0xFF
		}

		got2, _ := e.Get("k")
		if string(got2) != string(orig) {
			t.Fatalf("stored value mutated through returned slice")
		}
	})
}

// FuzzOperationsSequence: sequence operations and invariants check
func FuzzOperationsSequence(f *testing.F) {
	f.Add("a", "b", uint8(0))
	f.Add("", "k", uint8(1))
	f.Add("ключ", "key", uint8(2))

	f.Fuzz(func(t *testing.T, k1, k2 string, opSeed uint8) {
		e := New()
		val := []byte("v")

		switch opSeed % 4 {
		case 0:
			e.Set(k1, val)
			if _, ok := e.Get(k1); !ok {
				t.Fatalf("Set then Get lost key %q", k1)
			}
		case 1:
			e.Set(k1, val)
			if deleted := e.Del(k1); deleted != 1 {
				t.Fatalf("Del existing key %q returned %d, want 1", k1, deleted)
			}
			if _, ok := e.Get(k1); ok {
				t.Fatalf("Get after Del still returns key %q", k1)
			}
		case 2:
			e.Set(k1, val)
			if !e.Expire(k1, time.Hour) {
				t.Fatalf("Expire existing key %q returned false", k1)
			}
			if _, ok := e.Get(k1); !ok {
				t.Fatalf("Get after long Expire lost key %q", k1)
			}
		case 3:
			// Del несуществующего не должен паниковать и не должен
			// затрагивать другой ключ.
			e.Set(k2, val)
			e.Del(k1)
			if k1 != k2 {
				if _, ok := e.Get(k2); !ok {
					t.Fatalf("Del(%q) corrupted key %q", k1, k2)
				}
			}
		}
	})
}
