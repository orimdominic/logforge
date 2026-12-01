package logforge

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestTokenise(t *testing.T) {
	cases := []struct {
		name      string
		line      string
		result    []string
		shouldErr bool
		errVal    error
	}{
		{
			name:   "plain tokens",
			line:   "2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west",
			result: []string{"2026-11-27T08:15:01.104Z", "INFO", "ip=198.51.100.12", "method=GET", "path=/api/v1/orders", "status=200", "latency_ms=14.2", "user=usr_8841", "region=eu-west"},
		},
		{
			name:   "mixed tokens",
			line:   `user=user_01 method="GET" region=us"east	note="user 05" house="  cole street"`,
			result: []string{"user=user_01", `method=GET`, `region=us"east`, "note=user 05", `house=  cole street`},
		},
		{
			name:      "blank line",
			line:      "",
			result:    nil,
			shouldErr: true,
			errVal:    ErrBlankLine,
		},
		{
			name:   "two-byte token",
			line:   "a= b=1",
			result: []string{"a=", `b=1`},
		}, {
			name:   "leading quote",
			line:   `"x y`,
			result: []string{`"x`, "y"},
		},
		{
			name:      "space only",
			line:      " ",
			result:    nil,
			shouldErr: true,
			errVal:    ErrBlankLine,
		}, {
			name:      "unterminated quote",
			line:      `2026-11-27T08:15:01.104Z INFO  ip="198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west`,
			result:    nil,
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
		{
			name:   "with tabs",
			line:   "2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12			method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west",
			result: []string{"2026-11-27T08:15:01.104Z", "INFO", "ip=198.51.100.12", "method=GET", "path=/api/v1/orders", "status=200", "latency_ms=14.2", "user=usr_8841", "region=eu-west"},
		},
		{
			name:   "with special characters",
			line:   `2026-11-27T08:15:01.104Z INFO ip=198.51.100.12	method=GET path=/api/v1/orders status=200 latency_ms=14.2 query="東京" note="café résumé"`,
			result: []string{"2026-11-27T08:15:01.104Z", "INFO", "ip=198.51.100.12", "method=GET", "path=/api/v1/orders", "status=200", "latency_ms=14.2", `query=東京`, "note=café résumé"},
		},
		{
			name:   "corrupt line without data",
			line:   "CORRUPT_LINE_WITHOUT_TIMESTAMP_OR_FIELDS ::",
			result: []string{`CORRUPT_LINE_WITHOUT_TIMESTAMP_OR_FIELDS`, "::"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tokens, err := tokenise([]byte(c.line))
			if c.shouldErr && !errors.Is(err, c.errVal) {
				t.Fatalf("\nwant %q\ngot %q", c.errVal, err)
			}

			if !c.shouldErr && !slices.Equal(c.result, tokens) {
				t.Fatalf("\nwant %q\ngot %q", c.result, tokens)
			}
		})
	}
}

func TestParseLine(t *testing.T) {
	cases := []struct {
		name      string
		timeStr   string
		line      string
		result    Record
		shouldErr bool
		errVal    error
	}{
		{
			name:    "plain tokens",
			timeStr: "2026-11-27T08:15:01.104Z",
			line:    "2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west",
			result: Record{
				Level:     LevelInfo,
				IP:        "198.51.100.12",
				Method:    "GET",
				Path:      "/api/v1/orders",
				Status:    200,
				LatencyMS: 14.2,
				Fields: map[string]string{
					"user":       "usr_8841",
					"region":     "eu-west",
					"ip":         "198.51.100.12",
					"method":     "GET",
					"path":       "/api/v1/orders",
					"status":     "200",
					"latency_ms": "14.2",
				},
			},
		},
		{
			name:      "corrupted line without data",
			line:      "CORRUPT_LINE_WITHOUT_TIMESTAMP_OR_FIELDS ::",
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
		{
			name:      "invalid token",
			line:      `"x y`,
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
		{
			name:      "blank line",
			line:      ``,
			shouldErr: true,
			errVal:    ErrBlankLine,
		},
		{
			name:      "spaces only",
			line:      " ",
			shouldErr: true,
			errVal:    ErrBlankLine,
		},
		{
			name:      "bad latency",
			line:      `2026-11-27T08:15:01.104Z INFO latency_ms=fast`,
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
		{
			name:      "bad status",
			line:      `2026-11-27T08:15:01.104Z INFO status=abc`,
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
		{
			name:      "unknown level",
			line:      `2026-11-27T08:15:01.104Z TRACE ip=10.0.0.1`,
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
		{
			name:      "value only. no key",
			line:      `2026-11-27T08:15:01.104Z INFO =value`,
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
		{
			name:      "key only. no value",
			line:      `2026-11-27T08:15:01.104Z INFO ip`,
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
		{
			name:      "key/value level",
			line:      `2026-11-27T08:15:01.104Z level=info ip=10.0.0.1`,
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
		{
			name:      "carriage return",
			line:      "2026-11-27T08:15:01.104Z INFO ip=10.0.0.1\r",
			timeStr:   "2026-11-27T08:15:01.104Z",
			shouldErr: false,
			result: Record{
				IP:    "10.0.0.1",
				Level: LevelInfo,
				Fields: map[string]string{
					"ip": "10.0.0.1",
				},
			},
		},
		{
			name:      "single character",
			line:      `x`,
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
		{
			name:    "with special characters",
			line:    `2026-11-27T08:15:01.104Z WARN ip=198.51.100.12	method=GET	path=/api/v1/orders status=200 latency_ms=14.2 query="東京" note="café résumé"`,
			timeStr: "2026-11-27T08:15:01.104Z",
			result: Record{
				Level:     LevelWarn,
				IP:        "198.51.100.12",
				Method:    "GET",
				Path:      "/api/v1/orders",
				Status:    200,
				LatencyMS: 14.2,
				Fields: map[string]string{
					"query":      "東京",
					"note":       "café résumé",
					"ip":         "198.51.100.12",
					"method":     "GET",
					"path":       "/api/v1/orders",
					"status":     "200",
					"latency_ms": "14.2",
				},
			},
		},
		{
			name:      "missing required values",
			line:      `user=user_01 method="GET" region=us"east	note="user 05" house="  cole street"`,
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
		{
			name:    "timestamp and lowercase level only",
			line:    `2026-11-27T08:15:01.104Z info`,
			timeStr: "2026-11-27T08:15:01.104Z",
			result: Record{
				Level:  LevelInfo,
				Fields: map[string]string{},
			},
		},
		{
			name:    "duplicate key with value with equals and key with quote in value",
			line:    `2026-11-27T08:15:01.104Z INFO status=200 status=429 q=a=b x=y"z`,
			timeStr: "2026-11-27T08:15:01.104Z",
			result: Record{
				Level:  LevelInfo,
				Status: 429,
				Fields: map[string]string{
					"status": "429",
					"q":      "a=b",
					"x":      `y"z`,
				},
			},
		},
		{
			name:    "debug minimal",
			line:    "2026-11-27T08:15:05.112Z DEBUG ip=10.24.0.19 method=GET path=/healthz status=200 latency_ms=0.9",
			timeStr: "2026-11-27T08:15:05.112Z",
			result: Record{
				Level:     LevelDebug,
				IP:        "10.24.0.19",
				Method:    "GET",
				Status:    200,
				LatencyMS: 0.9,
				Path:      "/healthz",
				Fields: map[string]string{
					"ip":         "10.24.0.19",
					"method":     "GET",
					"path":       "/healthz",
					"status":     "200",
					"latency_ms": "0.9",
				},
			},
		},
		{
			name:    "trailing spaces",
			line:    "  2026-11-27T08:15:05.112Z INFO ip=10.24.0.19 status=200  ",
			timeStr: "2026-11-27T08:15:05.112Z",
			result: Record{
				Level:  LevelInfo,
				IP:     "10.24.0.19",
				Status: 200,
				Fields: map[string]string{
					"ip":     "10.24.0.19",
					"status": "200",
				},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.result.Time, _ = time.Parse(time.RFC3339Nano, c.timeStr)
			rec, err := ParseLine([]byte(c.line))
			if c.shouldErr && !errors.Is(err, c.errVal) {
				t.Fatalf("\nwant %q\ngot %q", c.errVal, err)
			}

			if !c.shouldErr && !cmp.Equal(rec, c.result) {
				fmt.Println(cmp.Diff(rec, c.result))
				t.Fatal("\nwant:", c.result, "\ngot:", rec)
			}
		})
	}
}
