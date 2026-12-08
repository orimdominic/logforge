package logforge

import (
	"cmp"
	"maps"
	"math"
	"slices"
)

type Aggregator struct {
	valid, invalid, blank uint64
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
	Count                              uint64
	SumMS, MinMS, MaxMS, P50, P90, P99 float64
	Buckets                            []BucketCount
}

type BucketCount struct {
	UpperMS float64
	Count   uint64
}

type Report struct {
	Total, Invalid, Blank uint64
	LevelCounts           [5]uint64
	StatusCounts          map[int]uint64
	KeyCounts             map[string]map[string]uint64
	Latency               LatencyStats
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

func WithTrackedField(field string) Option {
	return func(agg *Aggregator) {
		agg.keyCounts[field] = map[string]uint64{}
	}
}

type Offender struct {
	Key, Value string
	Count      uint64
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

func (agg *Aggregator) Add(rec Record) {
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

	for key := range agg.keyCounts {
		v, ok := rec.Fields[key]
		if !ok || len(v) == 0 {
			continue
		}
		val := rec.Fields[key]
		if agg.keyCounts[key] == nil {
			agg.keyCounts[key] = make(map[string]uint64)
		}
		agg.keyCounts[key][val]++
	}

	for key, flt := range agg.offenderFilters {
		v, ok := rec.Fields[key]
		if !ok || len(v) == 0 {
			continue
		}
		if flt(rec) {
			if agg.offenderFields[key] == nil {
				agg.offenderFields[key] = make(map[string]uint64)
			}
			agg.offenderFields[key][v]++
		}
	}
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
		LevelCounts:  [5]uint64(levelCounts),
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
