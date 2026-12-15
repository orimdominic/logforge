package logforge

import (
	"testing"
	"time"
)

func TestFilterStatusClass(t *testing.T) {
	tests := []struct {
		name        string
		statusClass string
		status      int
		want        bool
	}{
		{
			name:        "status:200; status class:2xx",
			statusClass: "2xx",
			status:      200,
			want:        true,
		},
		{
			name:        "status:210; status class:21x",
			statusClass: "21x",
			status:      210,
			want:        true,
		},
		{
			name:        "status:210; status class:210",
			statusClass: "210",
			status:      210,
			want:        true,
		},
		{
			name:        "status:200; status class:3xx",
			statusClass: "3xx",
			status:      200,
			want:        false,
		},
		{
			name:        "status:301; status class:2xx",
			statusClass: "2xx",
			status:      301,
			want:        false,
		},
		{
			name:        "invalid status class: `foo`",
			statusClass: "foo",
			status:      200,
			want:        false,
		},
		{
			name:        "invalid status class: `xxx`",
			statusClass: "xxx",
			status:      200,
			want:        false,
		},
		{
			name:        "invalid status class: `5`",
			statusClass: "5",
			status:      200,
			want:        false,
		},
		{
			name:        "invalid status class: `5`",
			statusClass: "2xx",
			status:      0,
			want:        false,
		},
		{
			name:        "invalid status class: `foo` with invalid status",
			statusClass: "foo",
			status:      0,
			want:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flt := FilterStatusClass(tt.statusClass)
			got := flt(Record{Status: tt.status})
			if got != tt.want {
				t.Errorf("FilterStatusClass(%s) = %v, want %v", tt.statusClass, got, tt.want)
			}
		})
	}
}

func TestFilterStatusRange(t *testing.T) {
	tests := []struct {
		name             string
		min, max, status int
		want             bool
	}{
		{
			name:   "min:400; max:599, status:400",
			min:    400,
			max:    599,
			status: 400,
			want:   true,
		},
		{
			name:   "min:200; max:299; status:400",
			min:    200,
			max:    299,
			status: 400,
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flt := FilterStatusRange(tt.min, tt.max)
			got := flt(Record{Status: tt.status})
			if got != tt.want {
				t.Errorf("FilterStatusRange() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterStatusClasses(t *testing.T) {
	tests := []struct {
		name          string
		statusClasses []int
		status        int
		want          bool
	}{
		{
			name:          "rec.Status is in statuses",
			statusClasses: []int{200, 201},
			status:        200,
			want:          true,
		},
		{
			name:          "rec.Status is not statuses",
			statusClasses: []int{200, 201},
			status:        210,
			want:          false,
		},
		{
			name:          "no statuses provided",
			statusClasses: []int{},
			status:        200,
			want:          true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flt := FilterStatusClasses(tt.statusClasses)
			got := flt(Record{Status: tt.status})
			if got != tt.want {
				t.Errorf("FilterStatusClasses() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterLevels(t *testing.T) {
	tests := []struct {
		name   string
		levels []Level
		level  Level
		want   bool
	}{
		{
			name:   "level is present",
			levels: []Level{LevelInfo, LevelDebug},
			level:  LevelDebug,
			want:   true,
		},
		{
			name:   "level is absent",
			levels: []Level{},
			level:  LevelDebug,
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flt := FilterLevels(tt.levels...)
			got := flt(Record{Level: tt.level})
			if got != tt.want {
				t.Errorf("FilterLevels() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterTimeRange(t *testing.T) {
	t1, _ := time.Parse(time.RFC3339Nano, "2026-11-27T08:15:03.890Z")
	t2 := t1.Add(time.Hour * 24)
	tests := []struct {
		name string
		t    time.Time
		want bool
	}{
		{
			name: "one second before t1",
			t:    t1.Add(-1 * time.Second),
			want: false,
		},
		{
			name: "exactly t1",
			t:    t1,
			want: true,
		},
		{
			name: "between t1 and t2",
			t:    t1.Add(time.Second * 1),
			want: true,
		},
		{
			name: "exactly t2",
			t:    t2,
			want: false,
		},
		{
			name: "one second after t2",
			t:    t2.Add(time.Second),
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flt := FilterTimeRange(t1, t2)
			got := flt(Record{Time: tt.t})
			if got != tt.want {
				t.Errorf("FilterTimeRange() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterMinLatency(t *testing.T) {
	minLatency := 10.0
	tests := []struct {
		name string
		ms   float64
		want bool
	}{
		{
			name: "log latency is greater",
			ms:   10.1,
			want: true,
		},
		{
			name: "log latency is less",
			ms:   9.9,
			want: false,
		},
		{
			name: "log latency is equal",
			ms:   10.0,
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flt := FilterMinLatency(minLatency)
			got := flt(Record{LatencyMS: tt.ms})
			if got != tt.want {
				t.Errorf("FilterMinLatency() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAnd(t *testing.T) {
	tests := []struct {
		name string
		ff   []Filter
		recs []Record
		want bool
	}{
		{
			name: "passes FilterStatusClass and FilterMinLatency",
			ff:   []Filter{FilterStatusClass("5xx"), FilterMinLatency(10)},
			recs: []Record{
				{Status: 500, LatencyMS: 11},
				{Status: 522, LatencyMS: 12},
			},
			want: true,
		},
		{
			name: "fails FilterStatusClass or FilterMinLatency",
			ff:   []Filter{FilterStatusClass("5xx"), FilterMinLatency(10)},
			recs: []Record{
				{Status: 200, LatencyMS: 11},
				{Status: 522, LatencyMS: 9},
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, rec := range tt.recs {
				flt := And(tt.ff...)
				got := flt(rec)
				if got != tt.want {
					t.Errorf("And() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestFilterField(t *testing.T) {
	tests := []struct {
		name     string
		fieldVal string
		mustEq   string
		want     bool
	}{
		{
			name:     "Fields[key] == value",
			fieldVal: "a",
			mustEq:   "a",
			want:     true,
		},
		{
			name:     "Fields[key] != value",
			fieldVal: "a",
			mustEq:   "b",
			want:     false,
		},
		{
			name:     "Fields[key] has empty value",
			fieldVal: "a",
			mustEq:   "",
			want:     true,
		},
		{
			name:   "no Fields[key]",
			mustEq: "",
			want:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flt := FilterField("key", tt.mustEq)
			var rec Record
			if len(tt.fieldVal) > 0 {
				rec = Record{
					Fields: map[string]string{
						"key": tt.fieldVal,
					}}
			}
			got := flt(rec)
			if got != tt.want {
				t.Errorf("FilterField() = %v, want %v", got, tt.want)
			}
		})
	}
}
