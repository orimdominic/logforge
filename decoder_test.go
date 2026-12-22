package logforge

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestJsonDecoder_Decode(t *testing.T) {
	tt := []struct {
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
					"level":      "INFO",
					"time":       "2026-11-27T08:15:01.104Z",
				},
			},
			timeStr: "2026-11-27T08:15:01.104Z",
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
		// TODO add tests from TestParseLine
	}

	dec := jsonDecoder{}
	for _, tc := range tt {
		got, err := dec.Decode(tc.line)
		if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
			t.Errorf("want %q\ngot %q", tc.wantErr, err)
		}

		if tc.wantErr != nil {
			continue
		}

		recTime, err := time.Parse(time.RFC3339Nano, tc.timeStr)
		if err != nil {
			t.Fatal(err)
		}
		tc.want.Time = recTime
		if !cmp.Equal(tc.want, got) {
			t.Error(cmp.Diff(tc.want, got))
		}
	}
}

func Test(t *testing.T) {

}
