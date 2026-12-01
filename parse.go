package logforge

import (
	"errors"
)

var ErrBlankLine = errors.New("blank line")
var ErrInvalidLine = errors.New("invalid line")

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelUnknown
)

func (l Level) String() string {
	switch l {
	case 0:
		return "DEBUG"
	case 1:
		return "INFO"
	case 2:
		return "WARN"
	case 3:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

type kind int

const (
	space kind = iota
	equal
	quote
	regular
)

func charKind(b byte) kind {
	if b == ' ' || b == '\t' || b == '\r' {
		return space
	}
	if b == '=' {
		return equal
	}
	if b == '"' {
		return quote
	}
	return regular
}

// tokenise breaks a log entry into tokens e.g `abc=123` and `INFO` are tokens
func tokenise(line []byte) ([]string, error) {
	if len(line) == 0 {
		return nil, ErrBlankLine
	}

	inQuote := false
	bb := make([]byte, 0, 64) // char buffer
	toks := make([]string, 0, 8)

	for i := range len(line) {
		b := line[i]
		k := charKind(b)

		if !inQuote {
			// when we encounter a `="`, we switch to quote mode
			if k == quote && i > 0 && charKind(line[i-1]) == equal {
				inQuote = true
				continue
			}

			if k == space && len(bb) == 0 {
				continue
			}

			// move the content of the char buffer to toks and empty the buffer
			if k == space {
				toks = append(toks, string(bb))
				bb = bb[:0]
				continue
			}

			bb = append(bb, b)
		} else {
			if k == quote {
				inQuote = false
				continue
			}

			bb = append(bb, b)
		}
	}

	if inQuote {
		return nil, ErrInvalidLine
	}

	if len(toks) == 0 {
		return nil, ErrBlankLine
	}

	if len(bb) > 0 {
		toks = append(toks, string(bb))
	}

	if len(toks) == 0 {
		return nil, ErrBlankLine
	}

	return toks, nil
}
