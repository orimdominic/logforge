package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/orimdominic/logforge"
)

var srcLog = filepath.Join("..", "..", "testdata", "fixture.log")

func TestRunExitCode(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{
			name: "no flags",
			args: []string{srcLog},
			want: 0,
		},
		{
			name: "invalid flag",
			args: []string{"-format", "xml", srcLog},
			want: 2,
		},
		{
			name: "unreadable file path",
			args: []string{t.TempDir()},
			want: 1,
		},
		{
			name: "-top without -key",
			args: []string{"-top", "5", srcLog},
			want: 2,
		},
		{
			name: "invalid severity",
			args: []string{"-severity", "UNKNOWN", srcLog},
			want: 2,
		},
		{
			name: "invalid status list",
			args: []string{"-status", "200,abc", srcLog},
			want: 2,
		},
		{
			name: "invalid latency",
			args: []string{"-min-latency", "fast", srcLog},
			want: 2,
		},
		{
			name: "max-tracked cap exceeded",
			args: []string{"-max-tracked", "2", "-key", "status", srcLog},
			want: 1,
		},
		{
			name: "invalid max-tracked",
			args: []string{"-max-tracked", "0", "-key", "status", srcLog},
			want: 2,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			agg := logforge.Aggregator{}
			_, exitCode, _ := run(tc.args, &agg)
			if exitCode != tc.want {
				t.Errorf("got %d; want %d\n", exitCode, tc.want)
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
			agg := logforge.Aggregator{}
			cfg, _, _ := run(tc.args, &agg)
			if cfg.out != tc.wantOut {
				t.Errorf("out: got %s; want %s\n", cfg.out, tc.wantOut)
			}
		})
	}
}

func TestInvalidOutSidecar(t *testing.T) {
	dir := t.TempDir()
	invLogOutPath := filepath.Join(dir, "invout.log")
	emptyLogsSrc := filepath.Join(dir, "fixture.empty.log")
	// #nosec G304 -- path is created inside t.TempDir().
	_, err := os.Create(emptyLogsSrc)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		args []string
		want string
		path string
	}{
		{
			name: "with invalid line in source logs",
			args: []string{"-invalid-out", invLogOutPath, srcLog},
			path: invLogOutPath,
			want: `CORRUPT_LINE_WITHOUT_TIMESTAMP_OR_FIELDS ::
`,
		},
		{
			name: "no invalid lines",
			args: []string{"-invalid-out", invLogOutPath, emptyLogsSrc},
			path: invLogOutPath,
			want: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			agg := logforge.Aggregator{}
			_, _, err := run(tc.args, &agg)
			if err != nil {
				t.Fatal(err)
			}

			bb, err := os.ReadFile(tc.path)
			if err != nil {
				t.Fatal(err)
			}
			got := string(bb)
			if got != tc.want {
				t.Errorf("want '%s';got '%s'", tc.want, got)
			}
		})
	}
}

func TestDeterministicReports(t *testing.T) {
	args := []string{"-format", "json", srcLog}
	agg := logforge.Aggregator{}
	_, _, err := run(args, &agg)
	if err != nil {
		t.Fatal(err)
	}
	rpt1 := agg.Report()

	_, _, err = run(args, &agg)
	if err != nil {
		t.Fatal(err)
	}

	rpt2 := agg.Report()
	if !cmp.Equal(rpt1, rpt2) {
		t.Error(cmp.Diff(rpt1, rpt2))
	}
}

func TestTruncatedLastLineIsInvalidLine(t *testing.T) {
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

	agg := logforge.Aggregator{}
	_, exitCode, err := run([]string{inLog}, &agg)
	if err != nil {
		t.Fatalf("want nil err; got %v", err)
	}
	if exitCode != 0 {
		t.Fatalf("want exitCode==0; got %d", exitCode)
	}

	rpt := agg.Report()
	if rpt.Blank != 1 || rpt.Invalid != 2 || rpt.Total != 9 {
		t.Errorf(
			"want blank=1 invalid=2 total=9 got blank=%d invalid=%d total=%d",
			rpt.Blank, rpt.Invalid, rpt.Total,
		)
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

	agg := logforge.Aggregator{}
	_, exitCode, err := run([]string{inLog}, &agg)
	if err != nil {
		t.Errorf("want nil err; got %v", err)
	}
	if exitCode != 0 {
		t.Errorf("want exitCode==0; got %v", exitCode)
	}
	rpt := agg.Report()
	if rpt.Blank != 1 || rpt.Invalid != 2 || rpt.Total != 9 {
		t.Errorf(
			"want blank=1 invalid=2 total=9 got blank=%d invalid=%d total=%d",
			rpt.Blank, rpt.Invalid, rpt.Total,
		)
	}
}

func TestMixedLines(t *testing.T) {
	lines := []byte(`2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west
{"time":"2026-11-27T08:15:01.104Z","level":"INFO","ip":"198.51.100.12","method":"GET","path":"/api/v1/orders","status":200,"latency_ms":14.2,"user":"usr_8841","region":"eu-west"}

corrupt-line
192.168.1.10 - john [21/Dec/2026:07:31:45 +0100] "GET /index.html HTTP/1.1" 200 1234`)
	inLog := filepath.Join(t.TempDir(), "mixed.log")
	// #nosec G703 -- File path is constructed from trusted test fixtures.
	err := os.WriteFile(inLog, lines, 0600)
	if err != nil {
		t.Fatal(err)
	}

	agg := logforge.Aggregator{}
	_, exitCode, err := run([]string{"-decode", "auto", inLog}, &agg)
	if err != nil {
		t.Errorf("want nil err; got %v", err)
	}
	if exitCode != 0 {
		t.Errorf("want exitCode==0; got %v", exitCode)
	}
	got := agg.Report()
	want := logforge.Report{Total: 3, Blank: 1, Invalid: 1}

	if got.Blank != want.Blank || want.Invalid != got.Invalid || got.Total != want.Total {
		t.Fatalf(
			"want blank=%d,invalid=%d,total=%d got blank=%d,invalid=%d,total=%d",
			want.Blank, want.Invalid, want.Total, got.Blank, got.Invalid, got.Total,
		)
	}
}

func TestReportsMatchAcrossFormats(t *testing.T) {
	reports := make([]string, 3)
	aggs := make([]*logforge.Aggregator, 3)
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "kv",
			args: []string{"-format", "json", "-decode", "kv", filepath.Join("../../testdata/golden.kv.log")},
		},
		{
			name: "json",
			args: []string{"-format", "json", "-decode", "json", filepath.Join("../../testdata/golden.json.log")},
		},
		{
			name: "clf",
			args: []string{"-format", "json", "-decode", "clf", filepath.Join("../../testdata/golden.clf.log")},
		},
	}

	for i, tt := range tests {
		agg := logforge.NewAggregator()
		cfg, _, err := run(tt.args, agg)
		if err != nil {
			t.Fatal(err)
		}
		buf := bytes.Buffer{}
		err = writeReport(&buf, agg, cfg)
		if err != nil {
			t.Fatal(err)
		}
		reports[i] = buf.String()
		aggs[i] = agg
	}

	for i, agg := range aggs {
		if agg.Report().Total != 1000 {
			t.Fatalf("agg[%d].Report().Total != 1000", i)
		}
	}

	if reports[0] != reports[1] {
		fmt.Println(reports[0], "\n", reports[1])
		t.Fatal("kv report != json report")
	}

	if reports[1] != reports[2] {
		t.Fatal("json report != clf report")
	}

	if reports[0] != reports[2] {
		t.Fatal("kv report != clf report")
	}
}
