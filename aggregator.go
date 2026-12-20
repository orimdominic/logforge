package logforge

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

type Aggregator struct {
	valid, invalid, blank uint64
	maxTracked            int
	levelCounts           [5]uint64
	statusCounts          map[int]uint64
	keyCounts             map[string]map[string]uint64
	offenderFilters       map[string]Filter
	offenderFields        map[string]map[string]uint64
	edges                 []float64
	latency               struct {
		count         uint64
		sum, min, max float64
		bucketCounts  []uint64
	}
}

type Option func(agg *Aggregator)

type LatencyStats struct {
	Count   uint64        `json:"count"`
	SumMS   float64       `json:"sum_ms"`
	MinMS   float64       `json:"min_ms"`
	MaxMS   float64       `json:"max_ms"`
	P50     float64       `json:"p50_ms"`
	P90     float64       `json:"p90_ms"`
	P99     float64       `json:"p99_ms"`
	Buckets []BucketCount `json:"buckets"`
}

func nullableFloat(f float64) *float64 {
	if math.IsInf(f, 1) {
		return nil
	}
	return &f
}

type BucketCount struct {
	UpperMS float64 `json:"upper_ms"`
	Count   uint64  `json:"count"`
}

func (bc BucketCount) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		UpperMS *float64 `json:"upper_ms"`
		Count   uint64   `json:"count"`
	}{
		UpperMS: nullableFloat(bc.UpperMS),
		Count:   bc.Count,
	})
}

type Levels [4]uint64

func (ll Levels) MarshalJSON() ([]byte, error) {
	kv := make(map[string]uint64, 4)
	for i, l := range ll {
		kv[Level(uint64(i)).String()] = l
	}
	return json.Marshal(kv)
}

type Report struct {
	Total        uint64                       `json:"total"`
	Invalid      uint64                       `json:"invalid"`
	Blank        uint64                       `json:"blank"`
	LevelCounts  Levels                       `json:"levels"`
	StatusCounts map[int]uint64               `json:"status"`
	KeyCounts    map[string]map[string]uint64 `json:"tracked"`
	Latency      LatencyStats                 `json:"latency"`
}

var DefaultBucketEdges = []float64{
	1, 5, 10, 25, 50,
	100, 250, 500, 1000,
	math.Inf(1),
}

func WithBuckets(edges ...float64) Option {
	return func(agg *Aggregator) {
		agg.edges = slices.Clone(edges)
		if len(agg.edges) < 1 {
			agg.edges = slices.Clone(DefaultBucketEdges)
			return
		}

		if !math.IsInf(agg.edges[len(agg.edges)-1], 1) {
			agg.edges = append(agg.edges, math.Inf(1))
		}
	}
}

func WithTrackedField(key string) Option {
	return func(agg *Aggregator) {
		if strings.TrimSpace(key) != "" {
			agg.keyCounts[key] = map[string]uint64{}
		}
	}
}

func WithMaxTracked(n int) Option {
	return func(agg *Aggregator) {
		agg.maxTracked = n
	}
}

type Offender struct {
	Key   string `json:"-"`
	Value string `json:"value"`
	Count uint64 `json:"count"`
}

func WithOffenderField(field string, flt Filter) Option {
	return func(agg *Aggregator) {
		agg.offenderFilters[field] = flt
	}
}

func NewAggregator(opts ...Option) *Aggregator {
	agg := &Aggregator{
		statusCounts:    map[int]uint64{},
		keyCounts:       map[string]map[string]uint64{},
		offenderFilters: map[string]Filter{},
		offenderFields:  map[string]map[string]uint64{},
		maxTracked:      1_000_000,
	}
	agg.latency.min = math.MaxFloat64

	for _, opt := range opts {
		opt(agg)
	}
	if agg.edges == nil {
		agg.edges = DefaultBucketEdges
	}
	agg.latency.bucketCounts = make([]uint64, len(agg.edges))

	return agg
}

func (agg *Aggregator) Add(rec Record) error {
	for key := range agg.keyCounts {
		val, ok := rec.Fields[key]
		if !ok || len(val) == 0 {
			continue
		}
		if agg.keyCounts[key] == nil {
			agg.keyCounts[key] = make(map[string]uint64)
		}

		_, ok = agg.keyCounts[key][val]
		fieldCountMaxed := len(agg.keyCounts[key]) >= agg.maxTracked
		if !ok && fieldCountMaxed {
			return fmt.Errorf(
				"tracked field %s reached the cap of %d distinct values",
				key, agg.maxTracked,
			)
		}
		agg.keyCounts[key][val]++
	}

	for key, flt := range agg.offenderFilters {
		val, ok := rec.Fields[key]
		if !ok || len(val) == 0 {
			continue
		}
		if !flt(rec) {
			continue
		}
		if agg.offenderFields[key] == nil {
			agg.offenderFields[key] = make(map[string]uint64)
		}

		_, ok = agg.offenderFields[key][val]
		fieldCountMaxed := len(agg.offenderFields[key]) >= agg.maxTracked
		if !ok && fieldCountMaxed {
			return fmt.Errorf(
				"tracked field %s reached the cap of %d distinct values",
				key, agg.maxTracked,
			)
		}
		agg.offenderFields[key][val]++
	}

	agg.valid++
	agg.levelCounts[rec.Level]++
	agg.statusCounts[rec.Status]++
	agg.latency.count++
	agg.latency.sum += rec.LatencyMS

	if rec.LatencyMS < agg.latency.min {
		agg.latency.min = rec.LatencyMS
	}

	if rec.LatencyMS > agg.latency.max {
		agg.latency.max = rec.LatencyMS
	}

	for i, edge := range agg.edges {
		if rec.LatencyMS <= edge {
			agg.latency.bucketCounts[i]++
			break
		}
	}

	return nil
}

func (agg *Aggregator) AddInvalid() {
	agg.invalid++
}

func (agg *Aggregator) AddBlank() {
	agg.blank++
}

func (agg *Aggregator) Report() Report {
	levelCounts := make([]uint64, 5)
	copy(levelCounts, agg.levelCounts[:])

	statusCounts := map[int]uint64{}
	maps.Copy(statusCounts, agg.statusCounts)

	keyCounts := make(map[string]map[string]uint64, len(agg.keyCounts))
	for key, val := range agg.keyCounts {
		if keyCounts[key] == nil {
			keyCounts[key] = make(map[string]uint64)
		}
		maps.Copy(keyCounts[key], val)
	}

	buckets := make([]BucketCount, len(agg.latency.bucketCounts))
	for i, count := range agg.latency.bucketCounts {
		buckets[i] = BucketCount{
			UpperMS: agg.edges[i],
			Count:   count,
		}
	}

	percentiles := calculatePercentiles(agg.edges, agg.latency.bucketCounts)

	var minLatency float64
	if agg.latency.min != math.MaxFloat64 {
		minLatency = (agg.latency.min)
	}

	return Report{
		Total:        agg.valid,
		Invalid:      agg.invalid,
		Blank:        agg.blank,
		LevelCounts:  Levels(levelCounts),
		StatusCounts: statusCounts,
		KeyCounts:    keyCounts,
		Latency: LatencyStats{
			Count:   agg.latency.count,
			SumMS:   agg.latency.sum,
			MinMS:   minLatency,
			MaxMS:   agg.latency.max,
			Buckets: buckets,
			P50:     percentiles[0],
			P90:     percentiles[1],
			P99:     percentiles[2],
		},
	}
}

func (agg *Aggregator) TopN(field string, n int) []Offender {
	if n < 0 {
		return []Offender{}
	}

	offenderMap, ok := agg.offenderFields[field]
	if !ok {
		return []Offender{}
	}

	offenders := make([]Offender, len(offenderMap))
	var i int
	for k, v := range offenderMap {
		offenders[i] = Offender{
			Key:   field,
			Value: k,
			Count: v,
		}
		i++
	}

	slices.SortStableFunc(offenders, func(a, b Offender) int {
		countCmp := cmp.Compare(b.Count, a.Count)
		if countCmp != 0 {
			return countCmp
		}
		return cmp.Compare(a.Value, b.Value)
	})

	if n > len(offenders) {
		return offenders
	}

	return offenders[:n]
}

func calculatePercentiles(edges []float64, bucketCounts []uint64) [3]float64 {
	percentileEdges := [3]float64{0.5, 0.9, 0.99}
	percentiles := [3]float64{}
	var sumLatencies uint64
	for _, count := range bucketCounts {
		if count > 0 {
			sumLatencies += count
		}
	}

	if sumLatencies == 0 {
		return percentiles
	}

	for iPtile, ptileEdge := range percentileEdges {
		position := ptileEdge * float64(sumLatencies)
		var runTotal uint64
		for iBc, bc := range bucketCounts {
			runTotal += bc
			if float64(runTotal) >= position {
				runBefore := runTotal - bc
				var lower float64
				if iBc > 0 {
					lower = edges[iBc-1]
				}

				percentiles[iPtile] = lower + (edges[iBc]-lower)*(position-float64(runBefore))/float64(bc)

				if math.IsInf(percentiles[iPtile], 1) {
					percentiles[iPtile] = edges[len(edges)-2]
				}

				break
			}
		}
	}
	return percentiles
}
