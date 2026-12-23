package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/orimdominic/logforge"
)

func TestRunReportJsonOutput(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "json output with tracked and offenders",
			args: []string{"-format", "json", "-key", "ip", "-top", "3", srcLog},
			want: `{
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
			want: `{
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
			want: `{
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
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agg := logforge.Aggregator{}
			cfg, _, err := run(tt.args, &agg)
			if err != nil {
				t.Fatal(err)
			}
			buf := bytes.Buffer{}
			err = writeReport(&buf, &agg, cfg)
			if err != nil {
				t.Fatal(err)
			}
			outStr := buf.String()
			for line := range strings.SplitSeq(tt.want, "\n") {
				if !strings.Contains(outStr, line) {
					t.Errorf("outStr does not have %s", line)
				}
			}
		})
	}
}

func TestTableFormat(t *testing.T) {
	args := []string{"-status", "5xx", "-top", "5", "-key", "ip", srcLog}
	want := []string{
		"lines            total=3       invalid=1     blank=1",
		"levels           DEBUG=0       INFO=0        WARN=0    ERROR=3",
		"latencies(ms)    sum=3865.7    min=310.4     max=2105.3",
		"percentiles      p50=1000.0    p90=1000.0    p99=1000.0",
		"status           500(1) 502(1) 503(1)",
		"buckets          1.0(0) 5.0(0) 10.0(0) 25.0(0) 50.0(0)",
		"             100.0(0) 250.0(0) 500.0(1) 1000.0(0) +Inf(2)",
		"tracked(ip)      192.0.2.88(1)      198.51.100.12(1)",
		"             203.0.113.45(1)",
		"offenders(ip)    192.0.2.88(1)      198.51.100.12(1)",
		"             203.0.113.45(1)",
	}

	agg := logforge.Aggregator{}
	cfg, _, err := run(args, &agg)
	if err != nil {
		t.Fatal(err)
	}
	buf := bytes.Buffer{}
	err = writeReport(&buf, &agg, cfg)
	if err != nil {
		t.Fatal(err)
	}
	outStr := buf.String()
	for _, line := range want {
		if !strings.Contains(outStr, line) {
			t.Errorf("outStr does not have %q", line)
		}
	}
}
