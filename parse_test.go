package logforge

import (
	"errors"
	"slices"
	"testing"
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
