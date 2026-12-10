// Package intparse parses signed decimal integers directly from byte slices.
package intparse

import "errors"

var (
	ErrEmpty         = errors.New("intparse: empty input")
	ErrInvalidSyntax = errors.New("intparse: invalid syntax")
	ErrOverflow      = errors.New("intparse: integer overflow")
)

const (
	maxInt64Abs uint64 = 1<<63 - 1
	minInt64    int64  = -1 << 63
	minInt32    int64  = -1 << 31
	maxInt32    int64  = 1<<31 - 1
)

// ParseInt64 parses a base-10 signed integer from input without allocating.
// A single leading plus or minus sign is accepted.
func ParseInt64(input []byte) (int64, error) {
	if len(input) == 0 {
		return 0, ErrEmpty
	}

	negative := false
	switch input[0] {
	case '-':
		negative = true
		input = input[1:]
	case '+':
		input = input[1:]
	}
	if len(input) == 0 {
		return 0, ErrInvalidSyntax
	}

	limit := maxInt64Abs
	if negative {
		limit++
	}

	var n uint64
	for _, c := range input {
		if c < '0' || c > '9' {
			return 0, ErrInvalidSyntax
		}

		digit := uint64(c - '0')
		if n > (limit-digit)/10 {
			return 0, ErrOverflow
		}
		n = n*10 + digit
	}

	if !negative {
		return int64(n), nil
	}
	if n == maxInt64Abs+1 {
		return minInt64, nil
	}
	return -int64(n), nil
}

// ParseInt32 parses a base-10 signed integer and verifies that it fits int32.
func ParseInt32(input []byte) (int32, error) {
	n, err := ParseInt64(input)
	if err != nil {
		return 0, err
	}
	if n < minInt32 || n > maxInt32 {
		return 0, ErrOverflow
	}
	return int32(n), nil
}
