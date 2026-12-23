package logforge

import (
	"bytes"
	"encoding/json"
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

func skipByField(key string) bool {
	switch key {
	case "latency_ms", "path", "method", "ip", "level", "time", "status":
		return true
	}
	return false
}

func (jsd jsonDecoder) Decode(line []byte) (Record, error) {
	rec := Record{
		Fields: map[string]string{},
	}
	if !utf8.Valid(line) {
		return rec, ErrInvalidLine
	}
	if len(bytes.TrimSpace(line)) == 0 {
		return rec, ErrBlankLine
	}

	valByField := map[string]json.RawMessage{}
	err := json.Unmarshal(line, &valByField)
	if err != nil {
		return rec, ErrInvalidLine
	}

	var date string
	raw := valByField["time"]
	err = json.Unmarshal(raw, &date)
	if err != nil {
		return rec, ErrInvalidLine
	}
	rec.Time, err = time.Parse(time.RFC3339Nano, string(date))
	if err != nil {
		return rec, ErrInvalidLine
	}

	var levelStr string
	raw = valByField["level"]
	err = json.Unmarshal(raw, &levelStr)
	if err != nil {
		return rec, ErrInvalidLine
	}
	rec.Level, err = ParseLevel(levelStr)
	if err != nil {
		return rec, ErrInvalidLine
	}

	raw, ok := valByField["ip"]
	if ok {
		if bytes.Equal(raw, []byte("null")) {
			return rec, ErrInvalidLine
		}
		err = json.Unmarshal(raw, &rec.IP)
		if err != nil {
			return rec, ErrInvalidLine
		}
		rec.Fields["ip"] = rec.IP
	}

	raw, ok = valByField["status"]
	if ok {
		if bytes.Equal(raw, []byte("null")) {
			return rec, ErrInvalidLine
		}
		err = json.Unmarshal(raw, &rec.Status)
		if err != nil {
			return rec, ErrInvalidLine
		}
		rec.Fields["status"] = string(raw)
	}

	raw, ok = valByField["method"]
	if ok {
		if bytes.Equal(raw, []byte("null")) {
			return rec, ErrInvalidLine
		}
		err = json.Unmarshal(raw, &rec.Method)
		if err != nil {
			return rec, ErrInvalidLine
		}
		rec.Fields["method"] = rec.Method
	}

	raw, ok = valByField["path"]
	if ok {
		if bytes.Equal(raw, []byte("null")) {
			return rec, ErrInvalidLine
		}
		err = json.Unmarshal(raw, &rec.Path)
		if err != nil {
			return rec, ErrInvalidLine
		}
		rec.Fields["path"] = rec.Path
	}

	raw, ok = valByField["latency_ms"]
	if ok {
		if bytes.Equal(raw, []byte("null")) {
			return rec, ErrInvalidLine
		}
		err = json.Unmarshal(raw, &rec.LatencyMS)
		if err != nil {
			return rec, ErrInvalidLine
		}
		rec.Fields["latency_ms"] = string(raw)
	}

	for field, raw := range valByField {
		if len(raw) == 0 {
			return rec, ErrInvalidLine
		}
		if skipByField(field) {
			continue
		}
		switch raw[0] {
		case '"':
			var s string
			err := json.Unmarshal(raw, &s)
			if err != nil {
				return rec, ErrInvalidLine
			}
			rec.Fields[field] = s
		case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			rec.Fields[field] = string(raw)
		case 't', 'f':
			rec.Fields[field] = string(raw)
		default:
			return rec, ErrInvalidLine
		}
	}

	return rec, nil
}

type clfDecoder struct{}

func (clfd clfDecoder) Decode(line []byte) (Record, error) {
	return ParseLine(line)
}

type autoDecoder struct{}

func (autod autoDecoder) Decode(line []byte) (Record, error) {

	return ParseLine(line)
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
