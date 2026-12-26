package logforge

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type Decoder interface {
	Decode(line []byte) (Record, error)
}

type kvDecoder struct{}

func (kvd kvDecoder) Decode(line []byte) (Record, error) {
	return ParseLine(line)
}

type jsonDecoder struct{}

func skipNonPrimitive(dec *json.Decoder, token json.Token) error {
	delim, ok := token.(json.Delim)
	if !ok || (delim != '{' && delim != '[') {
		return nil
	}

	depth := 1

	for depth > 0 {
		tk, err := dec.Token()
		if err != nil {
			return err
		}
		delim, ok = tk.(json.Delim)
		if !ok { // then is a primitive key/token
			continue
		}
		switch delim {
		case '{', '[':
			depth++

		case '}', ']':
			depth--
		}
		if depth == 0 {
			return nil
		}
	}

	return nil
}

func (jsd jsonDecoder) Decode(line []byte) (Record, error) {
	var rec Record
	rec.Fields = map[string]string{}

	if !utf8.Valid(line) {
		return rec, ErrInvalidLine
	}
	if len(bytes.TrimSpace(line)) == 0 {
		return rec, ErrBlankLine
	}

	var hasTime bool
	var hasLevel bool
	dec := json.NewDecoder(bytes.NewReader(line))
	tk, err := dec.Token()
	if err != nil {
		return rec, ErrInvalidLine
	}
	delim, ok := tk.(json.Delim)
	if !ok || delim != '{' {
		return rec, ErrInvalidLine
	}

	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return rec, ErrInvalidLine
		}

		key, ok := token.(string)
		if !ok {
			return rec, ErrInvalidLine
		}

		switch key {
		case "time":
			val, err := dec.Token()
			if err != nil || val == nil {
				return rec, ErrInvalidLine
			}
			s, ok := val.(string)
			if !ok {
				return rec, ErrInvalidLine
			}
			rec.Time, err = time.Parse(time.RFC3339Nano, s)
			if err != nil {
				return rec, ErrInvalidLine
			}
			hasTime = true

		case "level":
			val, err := dec.Token()
			if err != nil || val == nil {
				return rec, ErrInvalidLine
			}
			s, ok := val.(string)
			if !ok {
				return rec, ErrInvalidLine
			}
			rec.Level, err = ParseLevel(s)
			if err != nil {
				return rec, ErrInvalidLine
			}
			hasLevel = true

		case "status":
			val, err := dec.Token()
			if err != nil || val == nil {
				return rec, ErrInvalidLine
			}
			f, ok := val.(float64)
			if !ok || math.Trunc(f) != f {
				return rec, ErrInvalidLine
			}
			rec.Status = int(f)
			rec.Fields["status"] = strconv.Itoa(int(f))

		case "latency_ms":
			val, err := dec.Token()
			if err != nil || val == nil {
				return rec, ErrInvalidLine
			}
			f, ok := val.(float64)
			if !ok {
				return rec, ErrInvalidLine
			}
			rec.LatencyMS = f
			rec.Fields["latency_ms"] = strconv.FormatFloat(f, 'f', -1, 64)

		case "ip":
			val, err := dec.Token()
			if err != nil || val == nil {
				return rec, ErrInvalidLine
			}
			s, ok := val.(string)
			if !ok {
				return rec, ErrInvalidLine
			}
			rec.IP = s
			rec.Fields["ip"] = s

		case "method":
			val, err := dec.Token()
			if err != nil || val == nil {
				return rec, ErrInvalidLine
			}
			s, ok := val.(string)
			if !ok {
				return rec, ErrInvalidLine
			}
			rec.Method = s
			rec.Fields["method"] = s

		case "path":
			val, err := dec.Token()
			if err != nil || val == nil {
				return rec, ErrInvalidLine
			}
			s, ok := val.(string)
			if !ok {
				return rec, ErrInvalidLine
			}
			rec.Path = s
			rec.Fields["path"] = s

		default:
			val, err := dec.Token()
			if err != nil {
				return rec, ErrInvalidLine
			}
			if val == nil {
				continue
			}
			switch val := val.(type) {
			case string:
				rec.Fields[key] = val
			case bool:
				rec.Fields[key] = strconv.FormatBool(val)
			case float64:
				if math.Trunc(val) == val {
					rec.Fields[key] = strconv.Itoa(int(val))
					continue
				}
				rec.Fields[key] = strconv.FormatFloat(val, 'f', -1, 64)
			default:
				err := skipNonPrimitive(dec, val)
				if err != nil {
					return rec, ErrInvalidLine
				}
				continue
			}
		}
	}

	tk, err = dec.Token()
	if err != nil {
		return rec, ErrInvalidLine
	}
	delim, ok = tk.(json.Delim)
	if !ok || delim != '}' {
		return rec, ErrInvalidLine
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return rec, ErrInvalidLine
	}

	if !hasTime || !hasLevel {
		return rec, ErrInvalidLine
	}

	return rec, nil
}

type clfDecoder struct{}

func (clfd clfDecoder) Decode(line []byte) (Record, error) {
	rec := Record{
		Level:  LevelInfo,
		Fields: map[string]string{},
	}
	if !utf8.Valid(line) {
		return rec, ErrInvalidLine
	}
	if len(bytes.TrimSpace(line)) == 0 {
		return rec, ErrBlankLine
	}

	parts := strings.SplitN(string(line), " ", 4)
	if len(parts) != 4 {
		return rec, ErrInvalidLine
	}

	if parts[0] != "-" {
		rec.IP = parts[0]
		rec.Fields["ip"] = parts[0]
	}

	parts = strings.SplitN(parts[3], "] ", 2)
	if len(parts) != 2 {
		return rec, ErrInvalidLine
	}
	dateStr, ok := strings.CutPrefix(parts[0], "[")
	if !ok {
		return rec, ErrInvalidLine
	}
	date, err := time.Parse("02/Jan/2006:15:04:05 -0700", dateStr)
	if err != nil {
		return rec, ErrInvalidLine
	}
	rec.Time = date

	var nSpaces int
	var pos int
	for i := len(parts[1]) - 1; i >= 0; i-- {
		if parts[1][i] == ' ' {
			nSpaces++
		}
		if nSpaces == 2 {
			pos = i
			break
		}
	}
	if pos == 0 || nSpaces != 2 {
		return rec, ErrInvalidLine
	}
	end := parts[1][pos+1:]
	endParts := strings.Fields(end)
	if len(endParts) != 2 {
		return rec, ErrInvalidLine
	}

	if endParts[0] != "-" {
		rec.Status, err = strconv.Atoi(endParts[0])
		if err != nil {
			return rec, ErrInvalidLine
		}
		rec.Fields["status"] = endParts[0]
	}

	if endParts[1] != "-" {
		rec.Fields["bytes"] = endParts[1]
	}

	request := parts[1][:pos]
	request, ok = strings.CutPrefix(request, "\"")
	if !ok {
		return rec, ErrInvalidLine
	}
	request, ok = strings.CutSuffix(request, "\"")
	if !ok {
		return rec, ErrInvalidLine
	}
	parts = strings.Fields(request)
	if len(parts) != 3 {
		return rec, ErrInvalidLine
	}

	if parts[0] != "-" {
		rec.Method = parts[0]
		rec.Fields["method"] = parts[0]
	}

	if parts[1] != "-" {
		rec.Path = parts[1]
		rec.Fields["path"] = parts[1]
	}

	return rec, nil
}

type autoDecoder struct{}

func (autod autoDecoder) Decode(line []byte) (Record, error) {
	if !utf8.Valid(line) {
		return Record{}, ErrInvalidLine
	}

	trimmed := bytes.TrimSpace(line)
	if len(trimmed) == 0 {
		return Record{}, ErrBlankLine
	}

	if len(trimmed) > 1 && trimmed[0] == '{' && trimmed[len(trimmed)-1] == '}' {
		return jsonDecoder{}.Decode(line)
	}

	if len(trimmed) > 20 {
		_, err := time.Parse("2006-01-02T15:04:05", string(trimmed[:19]))
		if err == nil {
			return kvDecoder{}.Decode(line)
		}
	}

	return clfDecoder{}.Decode(line)
}

func NewDecoder(name string) Decoder {
	switch name {
	case "auto":
		return autoDecoder{}
	case "json":
		return jsonDecoder{}
	case "clf":
		return clfDecoder{}
	default:
		return kvDecoder{}
	}
}
