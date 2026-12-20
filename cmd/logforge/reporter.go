package main

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/orimdominic/logforge"
)

type srcReport struct {
	logforge.Report
	Offenders []logforge.Offender `json:"offenders"`
}

type reporter struct {
	report srcReport
}

func (r reporter) Table(wr io.Writer, trackedField string) error {
	twr := tabwriter.NewWriter(wr, 0, 0, 4, ' ', 0)
	rpt := r.report

	_, err := fmt.Fprintf(
		twr, "lines\ttotal=%d\tinvalid=%d\tblank=%d\n",
		rpt.Total, rpt.Invalid, rpt.Blank)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(twr, "levels\tDEBUG=%d\tINFO=%d\tWARN=%d\tERROR=%d\n",
		rpt.LevelCounts[0], rpt.LevelCounts[1], rpt.LevelCounts[2], rpt.LevelCounts[3])
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(
		twr, "latencies(ms)\tsum=%.2f\tmin=%.2f\tmax=%.2f\n",
		rpt.Latency.SumMS, rpt.Latency.MinMS, rpt.Latency.MaxMS)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(
		twr, "percentiles\tp50=%.2f\tp90=%.2f\tp99=%.2f\n",
		rpt.Latency.P50, rpt.Latency.P90, rpt.Latency.P99)
	if err != nil {
		return err
	}

	statusKeys := slices.Collect(maps.Keys(rpt.StatusCounts))
	slices.Sort(statusKeys)
	_, err = fmt.Fprint(twr, "status\t")
	if err != nil {
		return err
	}

	for i, key := range statusKeys {
		_, err = fmt.Fprintf(twr, "%d(%d) ", statusKeys[i], rpt.StatusCounts[key])
		if err != nil {
			return err
		}
		if i%6 == 5 {
			_, err = fmt.Fprintf(twr, "\n\t")
			if err != nil {
				return err
			}
		}
	}

	_, err = fmt.Fprintf(twr, "\n")
	if err != nil {
		return err
	}

	_, err = fmt.Fprint(twr, "buckets\t")
	if err != nil {
		return err
	}
	for i, bc := range rpt.Latency.Buckets {
		_, err = fmt.Fprintf(twr, "%.2f(%d) ", bc.UpperMS, bc.Count)
		if err != nil {
			return err
		}
		if i%5 == 4 {
			_, err = fmt.Fprintf(twr, "\n\t")
			if err != nil {
				return err
			}
		}
	}
	_, err = fmt.Fprint(twr, "\n")
	if err != nil {
		return err
	}

	if strings.TrimSpace(trackedField) != "" {
		_, err = fmt.Fprintf(twr, "tracked(%s)\t", trackedField)
		if err != nil {
			return err
		}
		tracked := rpt.KeyCounts[trackedField]
		trackedKeys := slices.Collect(maps.Keys(tracked))
		slices.Sort(trackedKeys)
		i := 0
		for _, tk := range trackedKeys {
			count := tracked[tk]
			_, err = fmt.Fprintf(twr, "%s(%d)\t", tk, count)
			if err != nil {
				return err
			}
			if i%2 == 1 {
				_, err = fmt.Fprintf(twr, "\n\t")
				if err != nil {
					return err
				}
			}
			i++
		}
		_, err = fmt.Fprint(twr, "\n")
		if err != nil {
			return err
		}

		_, err = fmt.Fprintf(twr, "offenders(%s)\t", trackedField)
		if err != nil {
			return err
		}
		for i, of := range rpt.Offenders {
			_, err = fmt.Fprintf(twr, "%s(%d)\t", of.Value, of.Count)
			if err != nil {
				return err
			}
			if i%2 == 1 {
				_, err = fmt.Fprintf(twr, "\n\t")
				if err != nil {
					return err
				}
			}
		}
	}

	err = twr.Flush()
	if err != nil {
		return err
	}

	return nil
}

func (r reporter) Json(wr io.Writer) error {
	bb, err := json.MarshalIndent(r.report, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(wr, string(bb))
	return err
}
