package logforge

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestJSONDecoder(t *testing.T) {
	tests := []struct {
		name    string
		line    []byte
		want    Record
		timeStr string
		wantErr error
	}{
		{
			name:    "corrupted line without data",
			line:    []byte("CORRUPT_LINE_WITHOUT_TIMESTAMP_OR_FIELDS ::"),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "blank line",
			line:    []byte("  "),
			wantErr: ErrBlankLine,
		},
		{
			name:    "null status",
			line:    []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","ip":"198.51.100.12","method":"GET","path":"/api/v1/orders","status":null,"latency_ms":14.2,"user":"usr_8841","region":"eu-west"}`),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "string status",
			line:    []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","ip":"198.51.100.12","method":"GET","path":"/api/v1/orders","status":"200","latency_ms":14.2,"user":"usr_8841","region":"eu-west"}`),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "null latency",
			line:    []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","ip":"198.51.100.12","method":"GET","path":"/api/v1/orders","status":200,"latency_ms":null,"user":"usr_8841","region":"eu-west"}`),
			wantErr: ErrInvalidLine,
			timeStr: "2026-11-27T08:15:01.104Z",
		},
		{
			name:    "string latency",
			line:    []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","ip":"198.51.100.12","method":"GET","path":"/api/v1/orders","status":200,"latency_ms":"14.2","user":"usr_8841","region":"eu-west"}`),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "numeric ip",
			line:    []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","ip":1}`),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "null ip",
			line:    []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","ip":null}`),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "null method",
			line:    []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","method":null}`),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "null path",
			line:    []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","path":null}`),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "valid json after object",
			line:    []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","path":"/api/login"}{"extra":1}`),
			wantErr: ErrInvalidLine,
		},
		{
			name: "valid json with all required fields",
			line: []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","ip":"198.51.100.12","method":"GET","path":"/api/v1/orders","status":200,"latency_ms":14.2,"user":"usr_8841"}`),
			want: Record{
				Level:     LevelInfo,
				IP:        "198.51.100.12",
				Method:    "GET",
				Path:      "/api/v1/orders",
				Status:    200,
				LatencyMS: 14.2,
				Fields: map[string]string{
					"user":       "usr_8841",
					"ip":         "198.51.100.12",
					"method":     "GET",
					"path":       "/api/v1/orders",
					"status":     "200",
					"latency_ms": "14.2",
				},
			},
			timeStr: "2026-11-27T08:15:01.104Z",
		},
		{
			name: "valid with only time and level",
			line: []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","user":"usr_8841"}`),
			want: Record{
				Level:     LevelInfo,
				IP:        "",
				Method:    "",
				Path:      "",
				Status:    0,
				LatencyMS: 0.0,
				Fields: map[string]string{
					"user": "usr_8841",
				},
			},
			timeStr: "2026-11-27T08:15:01.104Z",
		},
		{
			name: "valid with valid extras",
			line: []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","extraStr":"5","extraNum":5, "extraFloat":5.02, "extraBool1": true}`),
			want: Record{
				Level:     LevelInfo,
				IP:        "",
				Method:    "",
				Path:      "",
				Status:    0,
				LatencyMS: 0.0,
				Fields: map[string]string{
					"extraStr":   "5",
					"extraNum":   "5",
					"extraFloat": "5.02",
					"extraBool1": "true",
				},
			},
			timeStr: "2026-11-27T08:15:01.104Z",
		},
		{
			name: "contains null extra",
			line: []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","extraNull":null}`),
			want: Record{
				Level:     LevelInfo,
				IP:        "",
				Method:    "",
				Path:      "",
				Status:    0,
				LatencyMS: 0.0,
				Fields:    map[string]string{},
			},
			timeStr: "2026-11-27T08:15:01.104Z",
		},
		{
			name: "contains array extra",
			line: []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","extraArray":["1"]}`),
			want: Record{
				Level:     LevelInfo,
				IP:        "",
				Method:    "",
				Path:      "",
				Status:    0,
				LatencyMS: 0.0,
				Fields:    map[string]string{},
			},
			timeStr: "2026-11-27T08:15:01.104Z",
		},
		{
			name: "contains nested object exta",
			line: []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","extra":{"a":{"b":1},"list":[1,{"c":true}]},"ip":"x"}`),
			want: Record{
				Level:     LevelInfo,
				IP:        "x",
				Method:    "",
				Path:      "",
				Status:    0,
				LatencyMS: 0.0,
				Fields:    map[string]string{"ip": "x"},
			},
			timeStr: "2026-11-27T08:15:01.104Z",
		},
	}

	dec := NewDecoder("json")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dec.Decode(tt.line)
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("want %q\ngot %q", tt.wantErr, err)
			}

			if tt.wantErr == nil && err != nil {
				t.Fatalf("want nil error; got %q", err)
			}

			if tt.wantErr != nil {
				return
			}

			recTime, err := time.Parse(time.RFC3339Nano, tt.timeStr)
			if err != nil {
				t.Fatal(err)
			}
			tt.want.Time = recTime
			if !cmp.Equal(tt.want, got) {
				t.Fatal(cmp.Diff(tt.want, got))
			}
		})
	}
}

func TestCLFDecoder(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		timeStr string
		want    Record
		wantErr error
	}{
		{
			name:    "valid with all fields",
			line:    `192.168.1.10 - john [21/Dec/2026:07:31:45 +0100] "GET /index.html HTTP/1.1" 200 1234`,
			timeStr: "21/Dec/2026:07:31:45 +0100",
			want: Record{
				Level:     LevelInfo,
				Status:    200,
				LatencyMS: 0,
				IP:        "192.168.1.10",
				Method:    "GET",
				Path:      "/index.html",
				Fields: map[string]string{
					"bytes":  "1234",
					"ip":     "192.168.1.10",
					"method": "GET",
					"path":   "/index.html",
					"status": "200",
				},
			},
		},
		{
			name:    "valid with IP not set",
			line:    `- - - [21/Dec/2026:07:31:45 +0100] "GET /index.html HTTP/1.1" 200 1234`,
			timeStr: "21/Dec/2026:07:31:45 +0100",
			want: Record{
				Level:     LevelInfo,
				Status:    200,
				LatencyMS: 0,
				IP:        "",
				Method:    "GET",
				Path:      "/index.html",
				Fields: map[string]string{
					"bytes":  "1234",
					"method": "GET",
					"path":   "/index.html",
					"status": "200",
				},
			},
		},
		{
			name:    "valid bytes zero",
			line:    `10.0.0.1 - - [21/Dec/2026:07:31:45 +0000] "POST /api/login HTTP/1.0" 401 0`,
			timeStr: "21/Dec/2026:07:31:45 +0000",
			want: Record{
				Level:     LevelInfo,
				Status:    401,
				LatencyMS: 0,
				IP:        "10.0.0.1",
				Method:    "POST",
				Path:      "/api/login",
				Fields: map[string]string{
					"bytes":  "0",
					"ip":     "10.0.0.1",
					"method": "POST",
					"path":   "/api/login",
					"status": "401"},
			},
		},
		{
			name:    "valid with bytes not set",
			line:    `10.0.0.1 - - [21/Dec/2026:07:31:45 +0000] "POST /api/login HTTP/1.0" 401 -`,
			timeStr: "21/Dec/2026:07:31:45 +0000",
			want: Record{
				Level:     LevelInfo,
				Status:    401,
				LatencyMS: 0,
				IP:        "10.0.0.1",
				Method:    "POST",
				Path:      "/api/login",
				Fields: map[string]string{
					"ip":     "10.0.0.1",
					"method": "POST",
					"path":   "/api/login",
					"status": "401",
				},
			},
		},
		{
			name:    "valid with status not set",
			line:    `10.0.0.1 - - [21/Dec/2026:07:31:45 +0000] "POST /api/login HTTP/1.0" - 1234`,
			timeStr: "21/Dec/2026:07:31:45 +0000",
			want: Record{
				Level:     LevelInfo,
				Status:    0,
				LatencyMS: 0,
				IP:        "10.0.0.1",
				Method:    "POST",
				Path:      "/api/login",
				Fields: map[string]string{
					"bytes":  "1234",
					"ip":     "10.0.0.1",
					"method": "POST",
					"path":   "/api/login",
				},
			},
		},
		{
			name:    "valid with ip, status, method, path not set",
			line:    `- - - [21/Dec/2026:07:31:45 +0000] "- - HTTP/1.0" - 1234`,
			timeStr: "21/Dec/2026:07:31:45 +0000",
			want: Record{
				Level:     LevelInfo,
				Status:    0,
				LatencyMS: 0,
				IP:        "",
				Method:    "",
				Path:      "",
				Fields: map[string]string{
					"bytes": "1234",
				},
			},
		},
		{
			name:    "invalid request under-split",
			line:    `192.168.1.10 - john [21/Dec/2026:07:31:45 +0100] "GET" 200 1234`,
			wantErr: ErrInvalidLine,
		},
		{
			name:    "invalid status",
			line:    `192.168.1.10 - john [21/Dec/2026:07:31:45 +0100] "GET /index.html HTTP/1.1" abc 1234`,
			wantErr: ErrInvalidLine,
		},
		{
			name:    "invalid timestamp",
			line:    `192.168.1.10 - john [not-a-date] "GET /index.html HTTP/1.1" 200 1234`,
			wantErr: ErrInvalidLine,
		},
		{
			name:    "truncated line",
			line:    `192.168.1.10 - - [21/Dec/2026:07:31:45 +0100`,
			wantErr: ErrInvalidLine,
		},
	}

	dec := NewDecoder("clf")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dec.Decode([]byte(tt.line))
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("want %q\ngot %q", tt.wantErr, err)
			}

			if tt.wantErr == nil && err != nil {
				t.Fatalf("want nil error; got %q", err)
			}

			if tt.wantErr != nil {
				return
			}

			recTime, err := time.Parse("02/Jan/2006:15:04:05 -0700", tt.timeStr)
			if err != nil {
				t.Fatal(err)
			}
			tt.want.Time = recTime
			if !cmp.Equal(tt.want, got) {
				t.Error(cmp.Diff(tt.want, got))
			}
		})
	}
}

func TestAutoDecoderSingleLines(t *testing.T) {
	tests := []struct {
		name    string
		line    []byte
		want    Record
		timeStr string
		wantErr error
	}{
		{
			name:    "valid kv",
			timeStr: "2026-11-27T08:15:01.104Z",
			line:    []byte("2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west"),
			want: Record{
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
			name:    "valid json",
			line:    []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","ip":"198.51.100.12","method":"GET","path":"/api/v1/orders","status":200,"latency_ms":14.2,"user":"usr_8841","region":"eu-west"}`),
			timeStr: "2026-11-27T08:15:01.104Z",
			want: Record{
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
			name:    "valid clf",
			line:    []byte(`192.168.1.10 - john [21/Dec/2026:07:31:45 +0100] "GET /index.html HTTP/1.1" 200 1234`),
			timeStr: "2026-12-21T07:31:45+01:00",
			want: Record{
				Level:     LevelInfo,
				Status:    200,
				LatencyMS: 0,
				IP:        "192.168.1.10",
				Method:    "GET",
				Path:      "/index.html",
				Fields: map[string]string{
					"bytes":  "1234",
					"ip":     "192.168.1.10",
					"method": "GET",
					"path":   "/index.html",
					"status": "200",
				},
			},
		},
		{
			name:    "misdetection line",
			line:    []byte(`2026-11-27T08:15:01.104Z 192.168.1.10 - john [21/Dec/2026:07:31:45 +0100] "GET /index.html HTTP/1.1" 200 1234`),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "blank line",
			line:    []byte("  "),
			wantErr: ErrBlankLine,
		},
		{
			name:    "invalid 18-byte line",
			line:    []byte("2026-11-27T08:15:0"),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "invalid 1-byte line",
			line:    []byte("1"),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "invalid 5-byte line",
			line:    []byte("12345"),
			wantErr: ErrInvalidLine,
		},
	}

	dec := NewDecoder("auto")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dec.Decode(tt.line)
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("want %q got %q", tt.wantErr, err)
			}

			if tt.wantErr == nil && err != nil {
				t.Fatalf("want nil error; got %q", err)
			}

			if tt.wantErr != nil {
				return
			}

			recTime, err := time.Parse(time.RFC3339Nano, tt.timeStr)
			if err != nil {
				t.Fatal(err)
			}
			tt.want.Time = recTime
			if !cmp.Equal(tt.want, got) {
				t.Fatal(cmp.Diff(tt.want, got))
			}
		})
	}
}

func BenchmarkKVDecode(b *testing.B) {
	dec := NewDecoder("kv")
	line := []byte(`2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12 method=GET path=/api/v1/orders status=200`)
	b.ReportAllocs()
	for b.Loop() {
		_, err := dec.Decode(line)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkJSONDecode(b *testing.B) {
	dec := NewDecoder("json")
	line := []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","ip":"198.51.100.12","method":"GET","path":"/api/v1/orders","status":200}`)
	b.ReportAllocs()
	for b.Loop() {
		_, err := dec.Decode(line)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCLFDecode(b *testing.B) {
	dec := NewDecoder("clf")
	line := []byte(`198.51.100.12 - - [27/Nov/2026:08:15:01 +0000] "GET /api/v1/orders HTTP/1.1" 200 -`)
	b.ReportAllocs()
	for b.Loop() {
		_, err := dec.Decode(line)
		if err != nil {
			b.Fatal(err)
		}
	}
}
