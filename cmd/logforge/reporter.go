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

type outReport struct {
	logforge.Report
	Offenders []logforge.Offender `json:"offenders"`
}

func report(cfg *config, agg *logforge.Aggregator) (string, error) {
	aggReport := agg.Report()
	offenders := []logforge.Offender{}
	if cfg.key != "" && cfg.topN != 0 {
		offenders = agg.TopN(cfg.key, cfg.topN)
	}

	outRpt := outReport{
		aggReport,
		offenders,
	}

	if cfg.format == "json" {
		return reportJson(&outRpt)
	}

	return reportTable(cfg, &outRpt)
}

func reportJson(rpt *outReport) (string, error) {
	bb, err := json.MarshalIndent(rpt, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bb), nil
}

func reportTable(cfg *config, rpt *outReport) (string, error) {
	sb := strings.Builder{}
	wr := tabwriter.NewWriter(&sb, 0, 0, 4, ' ', 0)

	_, err := fmt.Fprintf(
		wr, "lines\ttotal=%d\tinvalid=%d\tblank=%d\n",
		rpt.Total, rpt.Invalid, rpt.Blank)
	if err != nil {
		return "", err
	}

	_, err = fmt.Fprintf(wr, "levels\tDEBUG=%d\tINFO=%d\tWARN=%d\tERROR=%d\n",
		rpt.LevelCounts[0], rpt.LevelCounts[1], rpt.LevelCounts[2], rpt.LevelCounts[3])
	if err != nil {
		return "", err
	}

	_, err = fmt.Fprintf(
		wr, "latencies(ms)\tsum=%.2f\tmin=%.2f\tmax=%.2f\n",
		rpt.Latency.SumMS, rpt.Latency.MinMS, rpt.Latency.MaxMS)
	if err != nil {
		return "", err
	}

	_, err = fmt.Fprintf(
		wr, "percentiles\tp50=%.2f\tp90=%.2f\tp99=%.2f\n",
		rpt.Latency.P50, rpt.Latency.P90, rpt.Latency.P99)
	if err != nil {
		return "", err
	}

	statusKeys := slices.Collect(maps.Keys(rpt.StatusCounts))
	slices.Sort(statusKeys)
	_, err = fmt.Fprint(wr, "status\t")
	if err != nil {
		return "", err
	}
	for i, key := range statusKeys {
		_, err = fmt.Fprintf(wr, "%d(%d) ", statusKeys[i], rpt.StatusCounts[key])
		if err != nil {
			return "", err
		}
		if i%6 == 5 {
			_, err = fmt.Fprintf(wr, "\n\t")
			if err != nil {
				return "", err
			}
		}
	}

	_, err = fmt.Fprintf(wr, "\n")
	if err != nil {
		return "", err
	}

	_, err = fmt.Fprint(wr, "buckets\t")
	if err != nil {
		return "", err
	}
	for i, bc := range rpt.Latency.Buckets {
		_, err = fmt.Fprintf(wr, "%.2f(%d) ", bc.UpperMS, bc.Count)
		if err != nil {
			return "", err
		}
		if i%5 == 4 {
			_, err = fmt.Fprintf(wr, "\n\t")
			if err != nil {
				return "", err
			}
		}
	}
	_, err = fmt.Fprint(wr, "\n")
	if err != nil {
		return "", err
	}

	if strings.TrimSpace(cfg.key) != "" {
		_, err = fmt.Fprintf(wr, "tracked(%s)\t", cfg.key)
		if err != nil {
			return "", err
		}
		tracked := rpt.KeyCounts[cfg.key]
		trackedKeys := slices.Collect(maps.Keys(tracked))
		slices.Sort(trackedKeys)
		i := 0
		for _, tk := range trackedKeys {
			count := tracked[tk]
			_, err = fmt.Fprintf(wr, "%s(%d)\t", tk, count)
			if err != nil {
				return "", err
			}
			if i%2 == 1 {
				_, err = fmt.Fprintf(wr, "\n\t")
				if err != nil {
					return "", err
				}
			}
			i++
		}
		_, err = fmt.Fprint(wr, "\n")
		if err != nil {
			return "", err
		}

		_, err = fmt.Fprintf(wr, "offenders(%s)\t", cfg.key)
		if err != nil {
			return "", err
		}
		for i, of := range rpt.Offenders {
			_, err = fmt.Fprintf(wr, "%s(%d)\t", of.Value, of.Count)
			if err != nil {
				return "", err
			}
			if i%2 == 1 {
				_, err = fmt.Fprintf(wr, "\n\t")
				if err != nil {
					return "", err
				}
			}
		}
	}
	err = wr.Flush()
	if err != nil {
		return "", err
	}

	return sb.String(), nil
}

func writeReport(wr io.Writer, report string) error {
	_, err := fmt.Fprint(wr, report)
	if err != nil {
		return fmt.Errorf("error writing report: %w", err)
	}
	return nil
}
