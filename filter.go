package logforge

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Filter func(rec Record) bool

func FilterLevels(levels ...Level) Filter {
	return func(rec Record) bool {
		return slices.Contains(levels, rec.Level)
	}
}

func FilterStatusRange(min, max int) Filter {
	return func(rec Record) bool {
		return rec.Status >= min && rec.Status <= max
	}
}

func FilterStatusClass(statusClass string) Filter {
	var exponent int
	for _, v := range statusClass {
		if strings.ToLower(string(v)) == "x" {
			exponent++
		}
	}

	min, err := strconv.Atoi(statusClass[:len(statusClass)-exponent])
	var max int
	if err == nil {
		min = min * (int(math.Pow(10, float64(exponent))))
		max = min + (int(math.Pow(10, float64(exponent)))) - 1
	}

	return func(rec Record) bool {
		if exponent >= 3 || err != nil {
			return false
		}

		return rec.Status >= min && rec.Status <= max
	}
}

func FilterStatusClasses(statuses []int) Filter {
	return func(rec Record) bool {
		if len(statuses) == 0 {
			return true
		}
		return slices.Contains(statuses, rec.Status)
	}
}

func FilterTimeRange(from, to time.Time) Filter {
	return func(rec Record) bool {
		isFrom := rec.Time.Equal(from) || rec.Time.After(from)
		isBefore := rec.Time.Before(to)

		if !from.IsZero() && to.IsZero() {
			return isFrom
		}
		if from.IsZero() && !to.IsZero() {
			return isBefore
		}
		if !from.IsZero() && !to.IsZero() {
			return isFrom && isBefore
		}
		return true
	}
}

func FilterField(key, value string) Filter {
	return func(rec Record) bool {
		v, ok := rec.Fields[key]
		if value == "" && ok {
			return true
		}
		if !ok {
			return false
		}
		return v == value
	}
}

func FilterMinLatency(ms float64) Filter {
	return func(rec Record) bool {
		return rec.LatencyMS >= ms
	}
}

func FilterMaxLatency(ms float64) Filter {
	return func(rec Record) bool {
		return rec.LatencyMS <= ms
	}
}

func And(flts ...Filter) Filter {
	return func(rec Record) bool {
		for _, flt := range flts {
			if !flt(rec) {
				return false
			}
		}
		return true
	}
}
