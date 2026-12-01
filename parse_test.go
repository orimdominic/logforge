package logforge

import (
	"errors"
	"slices"
	"testing"
)

func TestTokenise(t *testing.T) {
	cases := []struct {
		name    string
		line    string
		want    []string
		wantErr bool
		err     error
	}{
		{
			name:    "plain tokens",
			line:    "2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west",
			want:    []string{"2026-11-27T08:15:01.104Z", "INFO", "ip=198.51.100.12", "method=GET", "path=/api/v1/orders", "status=200", "latency_ms=14.2", "user=usr_8841", "region=eu-west"},
			wantErr: false,
			err:     nil,
		},
		{
			name:    "mixed tokens",
			line:    `user=user_01 method="GET" region=us"east	note="user 05" house="  cole street"`,
			want:    []string{"user=user_01", `method=GET`, `region=us"east`, "note=user 05", `house=  cole street`},
			wantErr: false,
			err:     nil,
		},
		{
			name:    "blank line",
			line:    "",
			want:    nil,
			wantErr: true,
			err:     ErrBlankLine,
		},
		{
			name:    "two-byte token",
			line:    "a= b=1",
			want:    []string{"a=", `b=1`},
			wantErr: false,
			err:     nil,
		}, {
			name:    "leading quote",
			line:    `"x y`,
			want:    []string{`"x`, "y"},
			wantErr: false,
			err:     nil,
		},
		{
			name:    "space only",
			line:    " ",
			want:    nil,
			wantErr: true,
			err:     ErrBlankLine,
		}, {
			name:    "unterminated quote",
			line:    `2026-11-27T08:15:01.104Z INFO  ip="198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west`,
			want:    nil,
			wantErr: true,
			err:     ErrInvalidLine,
		},
		{
			name:    "with tabs",
			line:    "2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12			method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west",
			want:    []string{"2026-11-27T08:15:01.104Z", "INFO", "ip=198.51.100.12", "method=GET", "path=/api/v1/orders", "status=200", "latency_ms=14.2", "user=usr_8841", "region=eu-west"},
			wantErr: false,
			err:     nil,
		},
		{
			name:    "with special characters",
			line:    `2026-11-27T08:15:01.104Z INFO ip=198.51.100.12	method=GET path=/api/v1/orders status=200 latency_ms=14.2 query="東京" note="café résumé"`,
			want:    []string{"2026-11-27T08:15:01.104Z", "INFO", "ip=198.51.100.12", "method=GET", "path=/api/v1/orders", "status=200", "latency_ms=14.2", `query=東京`, "note=café résumé"},
			wantErr: false,
			err:     nil,
		},
		{
			name:    "corrupt line without data",
			line:    "CORRUPT_LINE_WITHOUT_TIMESTAMP_OR_FIELDS ::",
			want:    []string{`CORRUPT_LINE_WITHOUT_TIMESTAMP_OR_FIELDS`, "::"},
			wantErr: false,
			err:     nil,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tokens, err := tokenise([]byte(c.line))
			if c.wantErr && err == nil {
				t.Fatalf("\nwant %q\ngot %q", c.err, err)
			}

			if c.wantErr && !errors.Is(err, c.err) {
				t.Fatalf("\nwant %q\ngot %q", c.err, err)
			}

			if !c.wantErr && !slices.Equal(c.want, tokens) {
				t.Fatalf("\nwant %q\ngot %q", c.want, tokens)
			}
		})
	}
}
