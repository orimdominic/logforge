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
	tests := []struct {
		name      string
		line      string
		want      []string
		shouldErr bool
		errVal    error
	}{
		{
			name: "plain tokens",
			line: "2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west",
			want: []string{"2026-11-27T08:15:01.104Z", "INFO", "ip=198.51.100.12", "method=GET", "path=/api/v1/orders", "status=200", "latency_ms=14.2", "user=usr_8841", "region=eu-west"},
		},
		{
			name: "mixed tokens",
			line: `user=user_01 method="GET" region=us"east	note="user 05" house="  cole street"`,
			want: []string{"user=user_01", `method=GET`, `region=us"east`, "note=user 05", `house=  cole street`},
		},
		{
			name:      "blank line",
			line:      "",
			want:      nil,
			shouldErr: true,
			errVal:    ErrBlankLine,
		},
		{
			name: "two-byte token",
			line: "a= b=1",
			want: []string{"a=", `b=1`},
		}, {
			name: "leading quote",
			line: `"x y`,
			want: []string{`"x`, "y"},
		},
		{
			name:      "space only",
			line:      " ",
			want:      nil,
			shouldErr: true,
			errVal:    ErrBlankLine,
		}, {
			name:      "unterminated quote",
			line:      `2026-11-27T08:15:01.104Z INFO  ip="198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west`,
			want:      nil,
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
		{
			name: "with tabs",
			line: "2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12			method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west",
			want: []string{"2026-11-27T08:15:01.104Z", "INFO", "ip=198.51.100.12", "method=GET", "path=/api/v1/orders", "status=200", "latency_ms=14.2", "user=usr_8841", "region=eu-west"},
		},
		{
			name: "with special characters",
			line: `2026-11-27T08:15:01.104Z INFO ip=198.51.100.12	method=GET path=/api/v1/orders status=200 latency_ms=14.2 query="東京" note="café résumé"`,
			want: []string{"2026-11-27T08:15:01.104Z", "INFO", "ip=198.51.100.12", "method=GET", "path=/api/v1/orders", "status=200", "latency_ms=14.2", `query=東京`, "note=café résumé"},
		},
		{
			name: "corrupt line without data",
			line: "CORRUPT_LINE_WITHOUT_TIMESTAMP_OR_FIELDS ::",
			want: []string{`CORRUPT_LINE_WITHOUT_TIMESTAMP_OR_FIELDS`, "::"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := tokenise([]byte(tt.line))
			if tt.shouldErr && !errors.Is(err, tt.errVal) {
				t.Fatalf("\nwant %q\ngot %q", tt.errVal, err)
			}

			if !tt.shouldErr && !slices.Equal(tt.want, tokens) {
				t.Fatalf("\nwant %q\ngot %q", tt.want, tokens)
			}
		})
	}
}

func TestParseLine(t *testing.T) {
	tests := []struct {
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
			name:      "invalid latency",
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
			name:      "invalid level format",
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
		{
			name:      "latency=nan",
			line:      `user=user_01 method="GET" region=us_east latency=NaN`,
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
		{
			name:      "latency=inf",
			line:      `user=user_01 method="GET" region=us_east latency=Inf`,
			shouldErr: true,
			errVal:    ErrInvalidLine,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.result.Time, _ = time.Parse(time.RFC3339Nano, tt.timeStr)
			rec, err := ParseLine([]byte(tt.line))
			if tt.shouldErr && !errors.Is(err, tt.errVal) {
				t.Fatalf("\nwant %q\ngot %q", tt.errVal, err)
			}

			if !tt.shouldErr && !cmp.Equal(rec, tt.result) {
				fmt.Println(cmp.Diff(rec, tt.result))
				t.Fatal("\nwant:", tt.result, "\ngot:", rec)
			}
		})
	}
}

func TestParseLineAllocations(t *testing.T) {
	line := []byte(`2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west`)
	wantMax := float64(30)
	allocs := testing.AllocsPerRun(300, func() {
		_, _ = ParseLine(line)
	})

	if allocs > wantMax {
		t.Errorf("want <= %.1f; got %.1f", wantMax, allocs)
	}
	t.Logf("ParseLineAllocations: %.1f allocs/op", allocs)
}

func BenchmarkParseLine(b *testing.B) {
	b.ReportAllocs()
	line := []byte(`2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west`)
	for b.Loop() {
		_, _ = ParseLine(line)
	}
}
