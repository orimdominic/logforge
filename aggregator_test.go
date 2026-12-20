package logforge

import (
	"errors"
	"log"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func logLines() []string {
	bb, err := os.ReadFile("testdata/fixture.log")
	if err != nil {
		log.Fatalf("err opening %s; %v\n", "testdata/fixture.log", err)
	}
	content := strings.TrimRight(string(bb), "\r\n") // handle Windows carriage return
	lines := strings.Split(content, "\n")
	return lines
}

func TestAdd(t *testing.T) {
	agg := NewAggregator(
		WithTrackedField("ip"),
		WithOffenderField("ip", FilterStatusClass("5xx")),
	)

	want := Report{
		Total:       9,
		Invalid:     1,
		Blank:       1,
		LevelCounts: [4]uint64{1, 3, 2, 3},
		StatusCounts: map[int]uint64{
			200: 3, 201: 1, 404: 1, 429: 1, 500: 1, 502: 1, 503: 1,
		},
		KeyCounts: map[string]map[string]uint64{
			"ip": map[string]uint64{
				"198.51.100.12": 3, "203.0.113.45": 2,
				"192.0.2.88": 2, "10.24.0.19": 1,
				"198.51.100.77": 1,
			},
		},
		Latency: LatencyStats{
			Count: 9,
			SumMS: 4033.8, MinMS: 0.9, MaxMS: 2105.3,
			P50: 37.5, P90: 1000, P99: 1000,
			Buckets: []BucketCount{
				{UpperMS: 1, Count: 1},
				{UpperMS: 5, Count: 0},
				{UpperMS: 10, Count: 1},
				{UpperMS: 25, Count: 2},
				{UpperMS: 50, Count: 1},
				{UpperMS: 100, Count: 1},
				{UpperMS: 250, Count: 0},
				{UpperMS: 500, Count: 1},
				{UpperMS: 1000, Count: 0},
				{UpperMS: math.Inf(1), Count: 2},
			},
		},
	}

	for _, line := range logLines() {
		rec, err := ParseLine([]byte(line))
		if err != nil && errors.Is(err, ErrBlankLine) {
			agg.AddBlank()
			continue
		}
		if err != nil && errors.Is(err, ErrInvalidLine) {
			agg.AddInvalid()
			continue
		}
		err = agg.Add(rec)
		if err != nil {
			t.Fatal(err)
		}
	}

	got := agg.Report()
	if !cmp.Equal(got, want) {
		t.Fatal(cmp.Diff(got, want))
	}

	wantTopN := []Offender{
		{
			Key:   "ip",
			Count: 1,
			Value: "192.0.2.88",
		},
		{
			Key:   "ip",
			Count: 1,
			Value: "198.51.100.12",
		},
		{
			Key:   "ip",
			Count: 1,
			Value: "203.0.113.45",
		},
	}
	gotTopN := agg.TopN("ip", 5)
	if !cmp.Equal(gotTopN, wantTopN) {
		t.Fatal(cmp.Diff(gotTopN, wantTopN))
	}

	wantTopN = []Offender{
		{
			Key:   "ip",
			Count: 1,
			Value: "192.0.2.88",
		},
		{
			Key:   "ip",
			Count: 1,
			Value: "198.51.100.12",
		},
	}
	gotTopN = agg.TopN("ip", 2)
	if !cmp.Equal(gotTopN, wantTopN) {
		t.Fatal(cmp.Diff(gotTopN, wantTopN))
	}

	wantTopN = []Offender{
		{
			Key:   "ip",
			Count: 1,
			Value: "192.0.2.88",
		},
		{
			Key:   "ip",
			Count: 1,
			Value: "198.51.100.12",
		},
		{
			Key:   "ip",
			Count: 1,
			Value: "203.0.113.45",
		},
	}
	gotTopN = agg.TopN("ip", 99)
	if !cmp.Equal(gotTopN, wantTopN) {
		t.Fatal(cmp.Diff(gotTopN, wantTopN))
	}

	wantTopN = []Offender{}
	gotTopN = agg.TopN("ip", 0)
	if !cmp.Equal(gotTopN, wantTopN) {
		t.Fatal(cmp.Diff(gotTopN, wantTopN))
	}

	wantTopN = []Offender{}
	gotTopN = agg.TopN("ip", -1)
	if !cmp.Equal(gotTopN, wantTopN) {
		t.Fatal(cmp.Diff(gotTopN, wantTopN))
	}

	wantTopN = []Offender{}
	gotTopN = agg.TopN("nosuchfield", 5)
	if !cmp.Equal(gotTopN, wantTopN) {
		t.Fatal(cmp.Diff(gotTopN, wantTopN))
	}
}

func TestAddWithCustomBuckets(t *testing.T) {
	agg := NewAggregator(
		WithBuckets(10, 100),
		WithTrackedField("ip"),
		WithOffenderField("ip", FilterStatusClass("5xx")),
	)

	want := Report{
		Total:       9,
		Invalid:     1,
		Blank:       1,
		LevelCounts: [4]uint64{1, 3, 2, 3},
		StatusCounts: map[int]uint64{
			200: 3, 201: 1, 404: 1, 429: 1, 500: 1, 502: 1, 503: 1,
		},
		KeyCounts: map[string]map[string]uint64{
			"ip": map[string]uint64{
				"198.51.100.12": 3, "203.0.113.45": 2,
				"192.0.2.88": 2, "10.24.0.19": 1,
				"198.51.100.77": 1,
			},
		},
		Latency: LatencyStats{
			Count: 9,
			SumMS: 4033.8, MinMS: 0.9, MaxMS: 2105.3,
			P50: 66.25, P90: 100, P99: 100,
			Buckets: []BucketCount{
				{UpperMS: 10, Count: 2},
				{UpperMS: 100, Count: 4},
				{UpperMS: math.Inf(1), Count: 3},
			},
		},
	}

	for _, line := range logLines() {
		rec, err := ParseLine([]byte(line))

		if err != nil && errors.Is(err, ErrInvalidLine) {
			agg.AddInvalid()
			continue
		}
		if err != nil && errors.Is(err, ErrBlankLine) {
			agg.AddBlank()
			continue
		}

		err = agg.Add(rec)
		if err != nil {
			t.Fatal(err)
		}
	}

	got := agg.Report()
	if !cmp.Equal(got, want) {
		t.Fatal(cmp.Diff(got, want))
	}
}

func TestAddWithTopN(t *testing.T) {
	agg := NewAggregator(
		WithOffenderField("path", FilterMinLatency(1000)),
	)

	want := []Offender{
		{
			Key:   "path",
			Value: "/api/v1/checkout",
			Count: 1,
		},
		{
			Key:   "path",
			Value: "/api/v1/orders",
			Count: 1,
		},
	}

	for _, line := range logLines() {
		rec, err := ParseLine([]byte(line))
		if err == nil {
			_ = agg.Add(rec)
		}
	}

	got := agg.TopN("path", 10)
	if !cmp.Equal(got, want) {
		t.Fatal(cmp.Diff(got, want))
	}
}

func TestAddWithMaxTracked(t *testing.T) {
	const maxTracked = 2
	agg := NewAggregator(
		WithMaxTracked(maxTracked),
		WithTrackedField("user"),
	)
	lines := `2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west
2026-11-27T08:15:02.419Z WARN  ip=203.0.113.45 method=POST path=/api/v1/payments status=429 latency_ms=82.5 user=usr_8842
2026-11-27T08:15:03.002Z ERROR ip=192.0.2.88 method=POST path=/api/v1/checkout status=502 latency_ms=1450.0 user=usr_8843`
	var aggErr error
	for line := range strings.SplitSeq(lines, "\n") {
		rec, err := ParseLine([]byte(line))
		if err != nil {
			t.Error(err)
		}
		aggErr = agg.Add(rec)
	}

	if aggErr == nil {
		t.Error("want error when field exeeds agg.maxTracked; got nil")
	}

	if !strings.Contains(aggErr.Error(), "user") || !strings.Contains(aggErr.Error(), "2") {
		t.Error("error message does not contain field name and cap")
	}

	if len(agg.Report().KeyCounts["user"]) != maxTracked {
		t.Errorf("want len(agg.keyCounts['user'])==%d; got len(agg.keyCounts['user'])==%d", maxTracked, (len(agg.Report().KeyCounts["user"])))
	}
}

func TestAddWithMaxTrackedAndOffender(t *testing.T) {
	const maxTracked = 2
	agg := NewAggregator(
		WithMaxTracked(maxTracked),
		WithTrackedField("status"),
		WithOffenderField("user", And()),
	)
	lines := `2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west
2026-11-27T08:15:02.419Z WARN  ip=203.0.113.45 method=POST path=/api/v1/payments status=200 latency_ms=82.5 user=usr_8842
2026-11-27T08:15:03.002Z ERROR ip=192.0.2.88 method=POST path=/api/v1/checkout status=200 latency_ms=1450.0 user=usr_8843`
	var aggErr error
	for line := range strings.SplitSeq(lines, "\n") {
		rec, err := ParseLine([]byte(line))
		if err != nil {
			t.Error(err)
		}
		aggErr = agg.Add(rec)
	}

	if aggErr == nil {
		t.Error("want error when field exeeds agg.maxTracked; got nil")
	}

	if !strings.Contains(aggErr.Error(), "user") || !strings.Contains(aggErr.Error(), "2") {
		t.Error("error message does not contain field name and cap")
	}

	if len(agg.offenderFields["user"]) != maxTracked {
		t.Errorf("want len(agg.offenderFields['user'])==%d; got len(agg.offenderFields['user'])==%d", maxTracked, (len(agg.offenderFields["user"])))
	}
}

func TestAddWithSnapshotImmunity(t *testing.T) {
	agg := NewAggregator(
		WithTrackedField("ip"),
		WithOffenderField("ip", FilterStatusClass("5xx")),
	)

	want := Report{
		Total:       9,
		Invalid:     1,
		Blank:       1,
		LevelCounts: [4]uint64{1, 3, 2, 3},
		StatusCounts: map[int]uint64{
			200: 3, 201: 1, 404: 1, 429: 1, 500: 1, 502: 1, 503: 1,
		},
		KeyCounts: map[string]map[string]uint64{
			"ip": map[string]uint64{
				"198.51.100.12": 3, "203.0.113.45": 2,
				"192.0.2.88": 2, "10.24.0.19": 1,
				"198.51.100.77": 1,
			},
		},
		Latency: LatencyStats{
			Count: 9,
			SumMS: 4033.8, MinMS: 0.9, MaxMS: 2105.3,
			P50: 37.5, P90: 1000, P99: 1000,
			Buckets: []BucketCount{
				{UpperMS: 1, Count: 1},
				{UpperMS: 5, Count: 0},
				{UpperMS: 10, Count: 1},
				{UpperMS: 25, Count: 2},
				{UpperMS: 50, Count: 1},
				{UpperMS: 100, Count: 1},
				{UpperMS: 250, Count: 0},
				{UpperMS: 500, Count: 1},
				{UpperMS: 1000, Count: 0},
				{UpperMS: math.Inf(1), Count: 2},
			},
		},
	}

	for _, line := range logLines() {
		rec, err := ParseLine([]byte(line))
		if err != nil && errors.Is(err, ErrBlankLine) {
			agg.AddBlank()
			continue
		}
		if err != nil && errors.Is(err, ErrInvalidLine) {
			agg.AddInvalid()
			continue
		}
		err = agg.Add(rec)
		if err != nil {
			t.Fatal(err)
		}
	}

	got := agg.Report()
	if !cmp.Equal(got, want) {
		t.Fatal(cmp.Diff(got, want))
	}

	rec, _ := ParseLine([]byte(logLines()[0]))
	err := agg.Add(rec)
	if err != nil {
		t.Fatal(err)
	}
	if !cmp.Equal(got, want) {
		t.Fatal(cmp.Diff(got, want))
	}
}

func TestAddWithEmptyAggregator(t *testing.T) {
	agg := NewAggregator()

	want := Report{
		Total:        0,
		Invalid:      0,
		Blank:        0,
		LevelCounts:  [4]uint64{0, 0, 0, 0},
		StatusCounts: map[int]uint64{},
		KeyCounts:    map[string]map[string]uint64{},
		Latency: LatencyStats{
			Count: 0,
			SumMS: 0, MinMS: 0, MaxMS: 0,
			P50: 0, P90: 0, P99: 0,
			Buckets: []BucketCount{
				{UpperMS: 1, Count: 0},
				{UpperMS: 5, Count: 0},
				{UpperMS: 10, Count: 0},
				{UpperMS: 25, Count: 0},
				{UpperMS: 50, Count: 0},
				{UpperMS: 100, Count: 0},
				{UpperMS: 250, Count: 0},
				{UpperMS: 500, Count: 0},
				{UpperMS: 1000, Count: 0},
				{UpperMS: math.Inf(1), Count: 0},
			},
		},
	}

	got := agg.Report()
	if !cmp.Equal(got, want) {
		t.Fatal(cmp.Diff(got, want))
	}

	gotTopN := agg.TopN("ip", 5)
	wantTopN := []Offender{}
	if !cmp.Equal(gotTopN, wantTopN) {
		t.Fatal(cmp.Diff(gotTopN, wantTopN))
	}
}

func TestAggregatorAddAllocations(t *testing.T) {
	line := []byte(`2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west`)
	rec, err := ParseLine(line)
	if err != nil {
		t.Fatal(err)
	}
	agg := NewAggregator()
	wantMax := float64(4)
	allocs := testing.AllocsPerRun(300, func() {
		err := agg.Add(rec)
		if err != nil {
			t.Fatal(err)
		}
	})

	if allocs > wantMax {
		t.Errorf("want <= %.1f; got %.1f", wantMax, allocs)
	}
	t.Logf("ParseLineAllocations: %.1f allocs/op", allocs)
}

func BenchmarkAggregatorAdd(b *testing.B) {
	b.ReportAllocs()
	line := []byte(`2026-11-27T08:15:01.104Z INFO  ip=198.51.100.12 method=GET path=/api/v1/orders status=200 latency_ms=14.2 user=usr_8841 region=eu-west`)
	rec, err := ParseLine(line)
	if err != nil {
		b.Fatal(err)
	}
	agg := NewAggregator()
	for b.Loop() {
		err = agg.Add(rec)
		if err != nil {
			b.Fatal(err)
		}
	}
}
