package logforge

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestJsonDecoder(t *testing.T) {
	tests := []struct {
		name    string
		line    []byte
		want    Record
		timeStr string
		wantErr error
	}{
		{
			name: "valid json",
			line: []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","ip":"198.51.100.12","method":"GET","path":"/api/v1/orders","status":200,"latency_ms":14.2,"user":"usr_8841","region":"eu-west"}`),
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
			timeStr: "2026-11-27T08:15:01.104Z",
		},
		{
			name: "valid with only time and level",
			line: []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","user":"usr_8841","region":"eu-west"}`),
			want: Record{
				Level:     LevelInfo,
				IP:        "",
				Method:    "",
				Path:      "",
				Status:    0,
				LatencyMS: 0.0,
				Fields: map[string]string{
					"user":   "usr_8841",
					"region": "eu-west",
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
			line: []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","extraNull":null`),
			wantErr: ErrInvalidLine,
		},
		{
			name: "contains array extra",
			line: []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","extraArray":["1"]`),
			wantErr: ErrInvalidLine,
		},
		{
			name: "contains object extra",
			line: []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","extraObject":{"key":"value"}}`),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "corrupted line without data",
			line:    []byte("CORRUPT_LINE_WITHOUT_TIMESTAMP_OR_FIELDS ::"),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "blank line",
			line:    []byte(""),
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
			name:    "null ip",
			line:    []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","ip":null`),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "null method",
			line:    []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","method":null`),
			wantErr: ErrInvalidLine,
		},
		{
			name:    "null path",
			line:    []byte(`{"time":"2026-11-27T08:15:01.104Z","level":"INFO","path":null`),
			wantErr: ErrInvalidLine,
		},
		// TODO add tests from TestParseLine
	}

	dec := jsonDecoder{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dec.Decode(tt.line)
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("want %q\ngot %q", tt.wantErr, err)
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

}
