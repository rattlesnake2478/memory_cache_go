package glob_test

import (
	"strings"
	"testing"

	"github.com/rattlesnake2478/memory_cache_go/internal/glob"
	"github.com/stretchr/testify/assert"
)

func TestMatch(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		value   string
		want    bool
	}{
		{name: "empty pattern and value", pattern: "", value: "", want: true},
		{name: "empty pattern non-empty value", pattern: "", value: "a", want: false},
		{name: "exact match", pattern: "key", value: "key", want: true},
		{name: "exact mismatch", pattern: "key", value: "keys", want: false},
		{name: "case sensitive", pattern: "Key", value: "key", want: false},
		{name: "star matches empty", pattern: "*", value: "", want: true},
		{name: "star matches slash and binary", pattern: "*", value: "a/b\x00\xff", want: true},
		{name: "question matches one byte", pattern: "a?c", value: "abc", want: true},
		{name: "question does not match zero bytes", pattern: "a?c", value: "ac", want: false},
		{name: "question matches slash", pattern: "a?c", value: "a/c", want: true},
		{name: "question matches one UTF-8 byte", pattern: "?", value: "é", want: false},
		{name: "character class", pattern: "file[0-9]", value: "file7", want: true},
		{name: "character class mismatch", pattern: "file[0-9]", value: "filex", want: false},
		{name: "multiple class characters", pattern: "[abc]", value: "b", want: true},
		{name: "reversed range", pattern: "[z-a]", value: "m", want: true},
		{name: "negated class", pattern: "[^a]", value: "b", want: true},
		{name: "negated class mismatch", pattern: "[^a]", value: "a", want: false},
		{name: "empty class", pattern: "[]", value: "a", want: false},
		{name: "negated empty class", pattern: "[^]", value: "a", want: true},
		{name: "unterminated class", pattern: "[abc", value: "b", want: true},
		{name: "unterminated class mismatch", pattern: "[abc", value: "z", want: false},
		{name: "escaped star", pattern: `literal\*`, value: "literal*", want: true},
		{name: "escaped star is literal", pattern: `literal\*`, value: "literal-x", want: false},
		{name: "escaped question", pattern: `literal\?`, value: "literal?", want: true},
		{name: "escaped backslash", pattern: `\\`, value: `\`, want: true},
		{name: "trailing backslash", pattern: `\`, value: `\`, want: true},
		{name: "escaped class delimiter", pattern: `[\]]`, value: "]", want: true},
		{name: "star crosses slash", pattern: "a/*", value: "a/b/c", want: true},
		{name: "consecutive stars", pattern: "a***c", value: "abc", want: true},
		{name: "backtracking stars", pattern: "a*b*c", value: "axbyc", want: true},
		{name: "trailing star", pattern: "prefix:*", value: "prefix:key", want: true},
		{name: "prefix mismatch", pattern: "prefix:*", value: "other:key", want: false},
		{name: "binary pattern", pattern: string([]byte{'a', 0x00, '?'}), value: string([]byte{'a', 0x00, 0xFF}), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, glob.Match(tt.pattern, tt.value))
		})
	}
}

func TestMatchLongInputs(t *testing.T) {
	value := strings.Repeat("a", 100_000) + "b"

	assert.True(t, glob.Match("*b", value))
	assert.False(t, glob.Match("*c", value))
}

func TestMatchNoAlloc(t *testing.T) {
	const (
		pattern = "prefix:*:[0-9]?suffix"
		value   = "prefix:tenant:7xsuffix"
	)

	var matched bool
	allocs := testing.AllocsPerRun(1000, func() {
		matched = glob.Match(pattern, value)
	})

	assert.True(t, matched)
	assert.Zero(t, allocs)
}

func FuzzMatch(f *testing.F) {
	f.Add("", "")
	f.Add("*", "prefix:key")
	f.Add("key:*", "key:value")
	f.Add("[a-z]?", "a1")
	f.Add(`prefix\*`, "prefix*")
	f.Add("[abc", "b")
	f.Add(string([]byte{0x00, 0xFF}), string([]byte{0x00, 0x7F}))

	f.Fuzz(func(t *testing.T, pattern, value string) {
		first := glob.Match(pattern, value)
		second := glob.Match(pattern, value)
		if first != second {
			t.Fatalf("Match(%q, %q) is not deterministic", pattern, value)
		}

		if !glob.Match("*", value) {
			t.Fatalf("wildcard '*' did not match %q", value)
		}
		if glob.Match("", value) != (value == "") {
			t.Fatalf("empty pattern mismatch for value %q", value)
		}
		if len(value) == 1 && !glob.Match("?", value) {
			t.Fatalf("'?' did not match single-byte value %q", value)
		}
	})
}

var benchmarkResult bool

func BenchmarkMatch(b *testing.B) {
	tests := []struct {
		name    string
		pattern string
		value   string
	}{
		{name: "exact", pattern: "prefix:tenant:key", value: "prefix:tenant:key"},
		{name: "star", pattern: "prefix:*", value: "prefix:tenant:key"},
		{name: "class", pattern: "prefix:[a-z]*:key", value: "prefix:tenant:key"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()

			for b.Loop() {
				benchmarkResult = glob.Match(tt.pattern, tt.value)
			}
		})
	}
}
