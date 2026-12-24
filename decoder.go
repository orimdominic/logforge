package logforge

import (
	"bytes"
	"encoding/json"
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
