// Package glob implements Redis-style glob matching for binary-safe strings.
package glob

// Match reports whether value fully matches pattern.
//
// Matching is byte-oriented and case-sensitive. Supported syntax:
//   - '*' matches any sequence of bytes, including '/';
//   - '?' matches exactly one byte;
//   - '[abc]' matches one byte from a set;
//   - '[a-z]' matches one byte from a range;
//   - '[^a]' negates a set or range;
//   - '\' escapes the following pattern byte.
//
// An unterminated character class extends to the end of the pattern, matching
// Redis stringmatchlen behavior. Match does not allocate.
func Match(pattern, value string) bool {
	patternPos := 0
	valuePos := 0
	starPatternPos := -1
	starValuePos := -1

	for valuePos < len(value) {
		if patternPos < len(pattern) {
			switch pattern[patternPos] {
			case '*':
				for patternPos < len(pattern) && pattern[patternPos] == '*' {
					patternPos++
				}
				if patternPos == len(pattern) {
					return true
				}
				starPatternPos = patternPos
				starValuePos = valuePos
				continue

			case '?':
				patternPos++
				valuePos++
				continue

			case '[':
				matched, next := matchClass(pattern, patternPos+1, value[valuePos])
				if matched {
					patternPos = next
					valuePos++
					continue
				}

			case '\\':
				if patternPos+1 < len(pattern) {
					patternPos++
				}
				if pattern[patternPos] == value[valuePos] {
					patternPos++
					valuePos++
					continue
				}

			default:
				if pattern[patternPos] == value[valuePos] {
					patternPos++
					valuePos++
					continue
				}
			}
		}

		if starPatternPos < 0 {
			return false
		}
		starValuePos++
		patternPos = starPatternPos
		valuePos = starValuePos
	}

	for patternPos < len(pattern) && pattern[patternPos] == '*' {
		patternPos++
	}
	return patternPos == len(pattern)
}

// matchClass parses the character class beginning immediately after '['.
// It returns the position immediately after the class.
func matchClass(pattern string, pos int, candidate byte) (matched bool, next int) {
	negated := pos < len(pattern) && pattern[pos] == '^'
	if negated {
		pos++
	}

	for {
		if pos >= len(pattern) {
			break
		}
		if pattern[pos] == ']' {
			pos++
			break
		}

		if pattern[pos] == '\\' && pos+1 < len(pattern) {
			pos++
			if pattern[pos] == candidate {
				matched = true
			}
			pos++
			continue
		}

		if pos+2 < len(pattern) && pattern[pos+1] == '-' {
			start := pattern[pos]
			end := pattern[pos+2]
			if start > end {
				start, end = end, start
			}
			if candidate >= start && candidate <= end {
				matched = true
			}
			pos += 3
			continue
		}

		if pattern[pos] == candidate {
			matched = true
		}
		pos++
	}

	if negated {
		matched = !matched
	}
	return matched, pos
}
