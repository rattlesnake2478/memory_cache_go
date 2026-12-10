package intparse_test

import (
	"errors"
	"strconv"
	"testing"

	"github.com/rattlesnake2478/memory_cache_go/internal/intparse"
)

func TestParseInt64(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr error
	}{
		{name: "zero", input: "0", want: 0},
		{name: "positive", input: "42", want: 42},
		{name: "negative", input: "-42", want: -42},
		{name: "plus", input: "+42", want: 42},
		{name: "leading zeros", input: "00042", want: 42},
		{name: "negative zero", input: "-0", want: 0},
		{name: "max int64", input: "9223372036854775807", want: 9223372036854775807},
		{name: "min int64", input: "-9223372036854775808", want: -9223372036854775808},
		{name: "empty", input: "", wantErr: intparse.ErrEmpty},
		{name: "lone minus", input: "-", wantErr: intparse.ErrInvalidSyntax},
		{name: "lone plus", input: "+", wantErr: intparse.ErrInvalidSyntax},
		{name: "leading space", input: " 1", wantErr: intparse.ErrInvalidSyntax},
		{name: "trailing space", input: "1 ", wantErr: intparse.ErrInvalidSyntax},
		{name: "letters", input: "12x", wantErr: intparse.ErrInvalidSyntax},
		{name: "double minus", input: "--1", wantErr: intparse.ErrInvalidSyntax},
		{name: "positive overflow", input: "9223372036854775808", wantErr: intparse.ErrOverflow},
		{name: "negative overflow", input: "-9223372036854775809", wantErr: intparse.ErrOverflow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := intparse.ParseInt64([]byte(tt.input))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseInt64(%q) error = %v, want %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("ParseInt64(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseInt32(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int32
		wantErr error
	}{
		{name: "zero", input: "0", want: 0},
		{name: "positive", input: "+42", want: 42},
		{name: "negative", input: "-42", want: -42},
		{name: "max int32", input: "2147483647", want: 2147483647},
		{name: "min int32", input: "-2147483648", want: -2147483648},
		{name: "positive overflow", input: "2147483648", wantErr: intparse.ErrOverflow},
		{name: "negative overflow", input: "-2147483649", wantErr: intparse.ErrOverflow},
		{name: "int64 overflow", input: "9223372036854775808", wantErr: intparse.ErrOverflow},
		{name: "invalid", input: "3.14", wantErr: intparse.ErrInvalidSyntax},
		{name: "empty", input: "", wantErr: intparse.ErrEmpty},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := intparse.ParseInt32([]byte(tt.input))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseInt32(%q) error = %v, want %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("ParseInt32(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseIntNoAlloc(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
		want  int64
	}{
		{name: "positive", input: []byte("3600"), want: 3600},
		{name: "negative", input: []byte("-3600"), want: -3600},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				got int64
				err error
			)
			allocs := testing.AllocsPerRun(1000, func() {
				got, err = intparse.ParseInt64(tt.input)
			})
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("ParseInt64(%q) = %d, want %d", tt.input, got, tt.want)
			}
			if allocs != 0 {
				t.Fatalf("ParseInt64 allocates %.1f times per call, want 0", allocs)
			}
		})
	}
}

func TestParseInt32NoAlloc(t *testing.T) {
	input := []byte("3600")

	var (
		got int32
		err error
	)
	allocs := testing.AllocsPerRun(1000, func() {
		got, err = intparse.ParseInt32(input)
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != 3600 {
		t.Fatalf("ParseInt32(%q) = %d, want 3600", input, got)
	}
	if allocs != 0 {
		t.Fatalf("ParseInt32 allocates %.1f times per call, want 0", allocs)
	}
}

func FuzzParseInt64(f *testing.F) {
	f.Add([]byte("0"))
	f.Add([]byte("-42"))
	f.Add([]byte("+42"))
	f.Add([]byte("9223372036854775807"))
	f.Add([]byte("-9223372036854775808"))
	f.Add([]byte("not-a-number"))

	f.Fuzz(func(t *testing.T, input []byte) {
		got, err := intparse.ParseInt64(input)
		if err != nil {
			return
		}

		canonical := []byte(strconv.FormatInt(got, 10))
		gotAgain, err := intparse.ParseInt64(canonical)
		if err != nil {
			t.Fatalf("ParseInt64(%q) after successful parse of %q: %v", canonical, input, err)
		}
		if gotAgain != got {
			t.Fatalf("round-trip mismatch: first %d, second %d", got, gotAgain)
		}
	})
}

var benchmarkInt64 int64

func BenchmarkParseInt64(b *testing.B) {
	input := []byte("-3600")
	b.ReportAllocs()

	for b.Loop() {
		n, err := intparse.ParseInt64(input)
		if err != nil {
			b.Fatal(err)
		}
		benchmarkInt64 = n
	}
}
