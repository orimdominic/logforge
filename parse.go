package logforge

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrBlankLine = errors.New("blank line")
var ErrInvalidLine = errors.New("invalid line")

type Level uint64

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

func ParseLevel(s string) (Level, error) {
	s = strings.ToUpper(s)
	switch s {
	case "DEBUG":
		return LevelDebug, nil
	case "INFO":
		return LevelInfo, nil
	case "WARN":
		return LevelWarn, nil
	case "ERROR":
		return LevelError, nil
	default:
		return LevelUnknown, fmt.Errorf("invalid log level: '%s'", s)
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

	if len(bb) > 0 {
		toks = append(toks, string(bb))
	}

	if len(toks) == 0 {
		return nil, ErrBlankLine
	}

	return toks, nil
}

type Record struct {
	Time             time.Time
	Level            Level
	Status           int
	LatencyMS        float64
	IP, Method, Path string
	Fields           map[string]string
}

func ParseLine(line []byte) (Record, error) {
	rec := Record{}
	if !utf8.Valid(line) {
		return rec, ErrInvalidLine
	}
	toks, err := tokenise(line)
	if err != nil {
		return rec, err
	}

	if len(toks) < 2 {
		return rec, ErrInvalidLine
	}

	rec.Time, err = time.Parse(time.RFC3339Nano, toks[0])
	if err != nil {
		return rec, ErrInvalidLine
	}

	rec.Level, err = ParseLevel(toks[1])
	if err != nil {
		return rec, ErrInvalidLine
	}

	rec.Fields = make(map[string]string, 8)
	for _, tk := range toks[2:] {
		k, v, found := strings.Cut(tk, "=")
		if !found {
			return rec, ErrInvalidLine
		}
		if len(k) == 0 {
			return rec, ErrInvalidLine
		}

		rec.Fields[k] = v
		switch k {
		case "ip":
			rec.IP = v
		case "method":
			rec.Method = v
		case "status":
			rec.Status, err = strconv.Atoi(v)
			if err != nil {
				return rec, ErrInvalidLine
			}
		case "path":
			rec.Path = v
		case "latency_ms":
			rec.LatencyMS, err = strconv.ParseFloat(v, 64)
			if err != nil || math.IsNaN(rec.LatencyMS) || math.IsInf(rec.LatencyMS, 0) {
				return rec, ErrInvalidLine
			}
		default:
			rec.Fields[k] = v
		}
	}

	return rec, nil
}
