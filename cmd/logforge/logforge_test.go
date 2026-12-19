package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

var srcLog = filepath.Join("..", "..", "testdata", "fixture.log")

func TestRunExitCode(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		wantExitCode int
	}{
		{
			name:         "no flags",
			args:         []string{srcLog},
			wantExitCode: 0,
		},
		{
			name:         "invalid flag",
			args:         []string{"-format", "xml", srcLog},
			wantExitCode: 2,
		},
		{
			name:         "unreadable file path",
			args:         []string{t.TempDir()},
			wantExitCode: 1,
		},
		{
			name:         "-top without -key",
			args:         []string{"-top", "5", srcLog},
			wantExitCode: 2,
		},
		{
			name:         "invalid severity",
			args:         []string{"-severity", "UNKNOWN", srcLog},
			wantExitCode: 2,
		},
		{
			name:         "invalid status list",
			args:         []string{"-status", "200,abc", srcLog},
			wantExitCode: 2,
		},
		{
			name:         "invalid latency",
			args:         []string{"-min-latency", "fast", srcLog},
			wantExitCode: 2,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, exitCode, _ := run(tc.args)
			if exitCode != tc.wantExitCode {
				t.Errorf("got %d; want %d\n", exitCode, tc.wantExitCode)
			}
		})
	}
}

func TestRunOut(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantOut string
	}{
		{
			name:    "use stdout",
			args:    []string{srcLog},
			wantOut: "-",
		},
		{
			name:    "use file",
			args:    []string{"-o", "result.txt", srcLog},
			wantOut: "result.txt",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, out, _, _ := run(tc.args)
			if out != tc.wantOut {
				t.Errorf("out: got %s; want %s\n", out, tc.wantOut)
			}
		})
	}
}

func TestRunReportJsonOutput(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantOut string
	}{
		{
			name: "json output with tracked and offenders",
			args: []string{"-format", "json", "-key", "ip", "-top", "3", srcLog},
			wantOut: `{
  "total": 9,
  "invalid": 1,
  "blank": 1,
  "levels": {
    "DEBUG": 1,
    "ERROR": 3,
    "INFO": 3,
    "WARN": 2
  },
  "status": {
    "200": 3,
    "201": 1,
    "404": 1,
    "429": 1,
    "500": 1,
    "502": 1,
    "503": 1
  },
  "tracked": {
    "ip": {
      "10.24.0.19": 1,
      "192.0.2.88": 2,
      "198.51.100.12": 3,
      "198.51.100.77": 1,
      "203.0.113.45": 2
    }
  },
  "latency": {
    "count": 9,
    "sum_ms": 4033.8,
    "min_ms": 0.9,
    "max_ms": 2105.3,
    "p50_ms": 37.5,
    "p90_ms": 1000,
    "p99_ms": 1000,
    "buckets": [
      {
        "upper_ms": 1,
        "count": 1
      },
      {
        "upper_ms": 5,
        "count": 0
      },
      {
        "upper_ms": 10,
        "count": 1
      },
      {
        "upper_ms": 25,
        "count": 2
      },
      {
        "upper_ms": 50,
        "count": 1
      },
      {
        "upper_ms": 100,
        "count": 1
      },
      {
        "upper_ms": 250,
        "count": 0
      },
      {
        "upper_ms": 500,
        "count": 1
      },
      {
        "upper_ms": 1000,
        "count": 0
      },
      {
        "upper_ms": null,
        "count": 2
      }
    ]
  },
  "offenders": [
    {
      "value": "198.51.100.12",
      "count": 3
    },
    {
      "value": "192.0.2.88",
      "count": 2
    },
    {
      "value": "203.0.113.45",
      "count": 2
    }
  ]
}`,
		},
		{
			name: "json output with -severity ERROR",
			args: []string{"-format", "json", "-severity", "ERROR", srcLog},
			wantOut: `{
  "total": 3,
  "invalid": 1,
  "blank": 1,
  "levels": {
    "DEBUG": 0,
    "ERROR": 3,
    "INFO": 0,
    "WARN": 0
  },
  "status": {
    "500": 1,
    "502": 1,
    "503": 1
  },
  "tracked": {},
  "latency": {
    "count": 3,
    "sum_ms": 3865.7000000000003,
    "min_ms": 310.4,
    "max_ms": 2105.3,
    "p50_ms": 1000,
    "p90_ms": 1000,
    "p99_ms": 1000,
    "buckets": [
      {
        "upper_ms": 1,
        "count": 0
      },
      {
        "upper_ms": 5,
        "count": 0
      },
      {
        "upper_ms": 10,
        "count": 0
      },
      {
        "upper_ms": 25,
        "count": 0
      },
      {
        "upper_ms": 50,
        "count": 0
      },
      {
        "upper_ms": 100,
        "count": 0
      },
      {
        "upper_ms": 250,
        "count": 0
      },
      {
        "upper_ms": 500,
        "count": 1
      },
      {
        "upper_ms": 1000,
        "count": 0
      },
      {
        "upper_ms": null,
        "count": 2
      }
    ]
  },
  "offenders": []
}`,
		},
		{
			name: "json output with filter by status, top and key=ip",
			args: []string{"-format", "json", "-status", "5xx", "-top", "5", "-key", "ip", srcLog},
			wantOut: `{
  "total": 3,
  "invalid": 1,
  "blank": 1,
  "levels": {
    "DEBUG": 0,
    "ERROR": 3,
    "INFO": 0,
    "WARN": 0
  },
  "status": {
    "500": 1,
    "502": 1,
    "503": 1
  },
  "tracked": {
    "ip": {
      "192.0.2.88": 1,
      "198.51.100.12": 1,
      "203.0.113.45": 1
    }
  },
  "latency": {
    "count": 3,
    "sum_ms": 3865.7000000000003,
    "min_ms": 310.4,
    "max_ms": 2105.3,
    "p50_ms": 1000,
    "p90_ms": 1000,
    "p99_ms": 1000,
    "buckets": [
      {
        "upper_ms": 1,
        "count": 0
      },
      {
        "upper_ms": 5,
        "count": 0
      },
      {
        "upper_ms": 10,
        "count": 0
      },
      {
        "upper_ms": 25,
        "count": 0
      },
      {
        "upper_ms": 50,
        "count": 0
      },
      {
        "upper_ms": 100,
        "count": 0
      },
      {
        "upper_ms": 250,
        "count": 0
      },
      {
        "upper_ms": 500,
        "count": 1
      },
      {
        "upper_ms": 1000,
        "count": 0
      },
      {
        "upper_ms": null,
        "count": 2
      }
    ]
  },
  "offenders": [
    {
      "value": "192.0.2.88",
      "count": 1
    },
    {
      "value": "198.51.100.12",
      "count": 1
    },
    {
      "value": "203.0.113.45",
      "count": 1
    }
  ]
}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, _, _, _ := run(tc.args)
			if out != tc.wantOut {
				t.Fatal(cmp.Diff(out, tc.wantOut))
			}
		})
	}
}

func TestInvalidOut(t *testing.T) {
	dir := t.TempDir()
	emptyLogPath := filepath.Join(dir, "empty.log")
	invLogPath := filepath.Join(dir, "inv.log")
	// #nosec G304 -- path is created inside t.TempDir().
	_, err := os.Create(invLogPath)
	if err != nil {
		t.Fatal(err)
	}
	emptyFxtPath := filepath.Join(dir, "fixture.empty.log")
	// #nosec G304 -- path is created inside t.TempDir().
	_, err = os.Create(emptyFxtPath)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		args    []string
		content string
		path    string
	}{
		{
			name: "with invalid line",
			args: []string{"-invalid-out", invLogPath, srcLog},
			content: `CORRUPT_LINE_WITHOUT_TIMESTAMP_OR_FIELDS ::
`,
			path: invLogPath},
		{
			name:    "no invalid lines",
			args:    []string{"-invalid-out", emptyLogPath, emptyFxtPath},
			content: ``,
			path:    emptyLogPath,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := run(tc.args)
			if err != nil {
				t.Error(err)
			}
			bb, err := os.ReadFile(tc.path)
			if err != nil {
				t.Error(err)
			}
			got := string(bb)
			if got != tc.content {
				t.Errorf("want %s; got %s", tc.content, got)
			}
		})
	}
}

func TestDeterministicInput(t *testing.T) {
	args := []string{"-format", "json", srcLog}
	out1, _, _, err := run(args)
	if err != nil {
		t.Error(err)
	}
	out2, _, _, err := run(args)
	if err != nil {
		t.Error(err)
	}
	if out1 != out2 {
		t.Errorf("%s != %s", out1, out2)
	}
}

func TestTableFormat(t *testing.T) {
	args := []string{"-status", "5xx", "-top", "5", "-key", "ip", srcLog}
	content := []string{
		"lines            total=3        invalid=1      blank=1",
		"levels           DEBUG=0        INFO=0         WARN=0    ERROR=3",
		"latencies(ms)    sum=3865.70    min=310.40     max=2105.30",
		"percentiles      p50=1000.00    p90=1000.00    p99=1000.00",
		"status           500(1) 502(1) 503(1)",
		"buckets          1.00(0) 5.00(0) 10.00(0) 25.00(0) 50.00(0)",
		"tracked(ip)      192.0.2.88(1)      198.51.100.12(1)",
		"203.0.113.45(1)",
		"offenders(ip)    192.0.2.88(1)      198.51.100.12(1)",
		"203.0.113.45(1)",
	}

	outStr, _, _, _ := run(args)
	for _, s := range content {
		if !strings.Contains(outStr, s) {
			t.Errorf("outStr does not have %s", s)
		}
	}
}

func TestTruncatedLastLine(t *testing.T) {
	// #nosec G304 -- Test file path is hardcoded and controlled by the test suite.
	srcBb, err := os.ReadFile(srcLog)
	if err != nil {
		t.Fatal(err)
	}
	lineBb := []byte(`2026-11-27T08:15:03.890Z INFO ip=198.51.100.12 method=GET path=/api/v1/products/42 latency_ms=6.8 status=20`)
	inLogBb := fmt.Append(srcBb, lineBb)
	inLog := filepath.Join(t.TempDir(), "in.log")
	// #nosec G703 -- File path is constructed from trusted test fixtures.
	err = os.WriteFile(inLog, inLogBb, 0600)
	if err != nil {
		t.Fatal(err)
	}

	s, _, exitCode, err := run([]string{inLog})
	if err != nil {
		t.Errorf("want nil err; got %v", err)
	}
	if exitCode != 0 {
		t.Errorf("want exitCode==0; got %v", exitCode)
	}
	if !strings.Contains(s, "total=9        invalid=2      blank=1") {
		t.Errorf("output string does not have 'total=9        invalid=2      blank=1' substring")
		t.Log(s)
	}
}

func TestInvalidUTF8(t *testing.T) {
	// #nosec G304 -- Test file path is hardcoded and controlled by the test suite.
	srcBb, err := os.ReadFile(srcLog)
	if err != nil {
		t.Fatal(err)
	}
	lineBb := []byte(`2026-11-27T08:15:03.890Z INFO ip=198.51.100.12 method=GET latency_ms=6.8 note=`)
	inLogBb := fmt.Append(srcBb, lineBb, 0xff, 0xfe, []byte(" status=200 path=/api/v1/products/42"))
	inLog := filepath.Join(t.TempDir(), "in.log")
	// #nosec G703 -- File path is constructed from trusted test fixtures.
	err = os.WriteFile(inLog, inLogBb, 0600)
	if err != nil {
		t.Fatal(err)
	}

	s, _, exitCode, err := run([]string{inLog})
	if err != nil {
		t.Errorf("want nil err; got %v", err)
	}
	if exitCode != 0 {
		t.Errorf("want exitCode==0; got %v", exitCode)
	}
	if !strings.Contains(s, "total=9        invalid=2      blank=1") {
		t.Errorf("output string does not have 'total=9        invalid=2      blank=1' substring")
		t.Log(s)
	}
}
