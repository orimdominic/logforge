package logforge

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"
)

type Decoder interface {
	Decode(line []byte) (Record, error)
}

type kvDecoder struct{}

func (kvd kvDecoder) Decode(line []byte) (Record, error) {
	return ParseLine(line)
}

type jsonDecoder struct{}

func (jsd jsonDecoder) Decode(line []byte) (Record, error) {
	rec := Record{
		Fields: map[string]string{},
	}
	if strings.TrimSpace(string(line)) == "" {
		return rec, ErrBlankLine
	}

	valByField := map[string]json.RawMessage{}
	err := json.Unmarshal(line, &valByField)
	if err != nil {
		return rec, ErrInvalidLine
	}
	required := map[string]bool{
		"time": true, "level": true, "ip": true, "status": true,
		"method": true, "path": true, "latency_ms": true,
	}
	for field := range required {
		v, ok := valByField[field]
		if !ok {
			return rec, ErrInvalidLine
		}
		invalid := bytes.Equal(v, []byte("null")) || bytes.Equal(v, []byte(""))
		if invalid {
			return rec, ErrInvalidLine
		}
		var s string
		err := json.Unmarshal(v, &s)
		if err != nil {
			rec.Fields[field] = string(v)
			continue
		}
		rec.Fields[field] = s
	}

	var timeStr string
	raw := valByField["time"]
	err = json.Unmarshal(raw, &timeStr)
	if err != nil {
		return rec, ErrInvalidLine
	}
	rec.Time, err = time.Parse(time.RFC3339Nano, string(timeStr))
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

	raw = valByField["ip"]
	err = json.Unmarshal(raw, &rec.IP)
	if err != nil {
		return rec, ErrInvalidLine
	}

	raw = valByField["status"]
	err = json.Unmarshal(raw, &rec.Status)
	if err != nil {
		return rec, ErrInvalidLine
	}

	raw = valByField["method"]
	err = json.Unmarshal(raw, &rec.Method)
	if err != nil {
		return rec, ErrInvalidLine
	}

	raw = valByField["path"]
	err = json.Unmarshal(raw, &rec.Path)
	if err != nil {
		return rec, ErrInvalidLine
	}

	raw = valByField["latency_ms"]
	err = json.Unmarshal(raw, &rec.LatencyMS)
	if err != nil {
		return rec, ErrInvalidLine
	}

	for key, val := range valByField {
		_, ok := required[key]
		if ok {
			continue
		}
		var s string
		err := json.Unmarshal(val, &s)
		if err != nil {
			rec.Fields[key] = string(val)
			continue
		}
		rec.Fields[key] = s
	}

	return rec, err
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
