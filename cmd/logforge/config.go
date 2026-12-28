package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/orimdominic/logforge"
)

type keyVals map[string]string

func (kv keyVals) String() string {
	return fmt.Sprint(map[string]string(kv))
}

func (kv keyVals) Set(val string) error {
	parts := strings.SplitN(val, "=", 2)
	if len(parts) < 2 {
		(kv)[parts[0]] = ""
		return nil
	}
	(kv)[parts[0]] = parts[1]
	return nil
}

type latency float64

func (lt *latency) String() string {
	if lt == nil {
		return ""
	}
	return fmt.Sprintf("%f", float64(*lt))
}

func (lt *latency) Set(val string) error {
	if val != "" {
		f, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return err
		}
		*lt = latency(f)
	}
	return nil
}

type flagsConfig struct {
	useStdin                     bool
	top, maxTracked              int
	key, status                  string
	filePaths                    []string
	minLatency, maxLatency       *latency
	out, invalidOut, bucketEdges string
	format, severity, from, to   string
	decoder                      string
	fields                       keyVals
}

type config struct {
	useStdin                                  bool
	topN, maxTracked                          int
	buckets                                   []float64
	from, to                                  time.Time
	levels                                    []logforge.Level
	filePaths                                 []string
	statuses                                  []int
	minLatency, maxLatency                    *latency
	format, out, invalidOut, key, statusClass string
	decoder                                   string
	fields                                    keyVals
}

func parseArgs(flg *flagsConfig, args []string) error {
	fs := flag.NewFlagSet("logforge", flag.ContinueOnError)
	flg.out = "-"
	flg.format = "table"
	flg.bucketEdges = "1,5,10,25,50,100,250,500,1000"
	flg.decoder = "kv"

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, `
░█░░░█▀█░█▀▀░█▀▀░█▀█░█▀▄░█▀▀░█▀▀
░█░░░█░█░█░█░█▀▀░█░█░█▀▄░█░█░█▀▀
░▀▀▀░▀▀▀░▀▀▀░▀░░░▀▀▀░▀░▀░▀▀▀░▀▀▀

Usage: logforge [flags] [file ...]
With no file name, it reads from stdin. You can submit more than one file.`)
		fs.PrintDefaults()
	}

	fs.StringVar(
		&flg.format, "format",
		flg.format, "Shape of the report. [table|json]",
	)
	fs.StringVar(
		&flg.severity, "severity",
		"", "Use only log lines with these severity levels; comma-separated list. [DEBUG,INFO,ERROR,WARN]",
	)
	fs.StringVar(
		&flg.from, "from",
		"", "Use only lines at and after this time. [time.RFC3339]",
	)
	fs.StringVar(
		&flg.to, "to",
		"", "Use only lines before this time. [time.RFC3339]",
	)
	fs.StringVar(
		&flg.out, "o",
		flg.out,
		"write the report to this file instead of stdout.",
	)
	fs.StringVar(
		&flg.invalidOut, "invalid-out",
		"", "write invalid lines to this file.",
	)
	fs.StringVar(
		&flg.bucketEdges, "bucket-edges",
		flg.bucketEdges,
		"custom latency bucket edges; comma-separated list.",
	)
	fs.StringVar(&flg.key, "key", "", "the field to use with -top")
	fs.StringVar(
		&flg.decoder, "decode", flg.decoder,
		"Indicates the log type (kv, clf, json, auto)",
	)

	fs.Var(
		flg.minLatency, "min-latency",
		"Use only lines greater than or equal to this latency. [milliseconds]",
	)
	fs.Var(
		flg.maxLatency, "max-latency",
		"Use only lines less than or equal to this latency. [milliseconds]",
	)
	fs.StringVar(
		&flg.status, "status",
		flg.status, "Use only lines with these status codes; comma-separated list or variant of nxx. [200,201|5xx]",
	)
	fs.IntVar(
		&flg.top, "top",
		0, "rank N most common values of a field. requires -key.",
	)
	fs.IntVar(
		&flg.maxTracked, "max-tracked",
		1_000_000, "max cap of tracked distinct values per field",
	)

	flg.fields = map[string]string{}
	fs.Var(
		&flg.fields, "field",
		"Use only lines that have this key/value pair; repeatable. `-field key1=val2 -field key2=val2`",
	)

	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		os.Exit(0)
	}
	if err != nil {
		return fmt.Errorf("unable to parse flags\n%w", err)
	}

	filePaths := fs.Args()
	if len(filePaths) == 0 {
		flg.useStdin = true
		return nil
	}
	flg.filePaths = filePaths

	return nil
}

func parseFlagsConfig(flg *flagsConfig, cfg *config) error {
	cfg.out = strings.TrimSpace(flg.out)
	cfg.key = strings.TrimSpace(flg.key)
	cfg.topN = flg.top
	cfg.fields = flg.fields
	cfg.format = strings.TrimSpace(flg.format)
	cfg.useStdin = flg.useStdin
	cfg.filePaths = flg.filePaths
	cfg.maxLatency = flg.maxLatency
	cfg.minLatency = flg.minLatency
	cfg.maxTracked = flg.maxTracked
	cfg.invalidOut = strings.TrimSpace(flg.invalidOut)
	cfg.decoder = flg.decoder

	if len(flg.from) > 0 {
		from, err := time.Parse(time.RFC3339Nano, flg.from)
		if err != nil {
			return err
		}
		cfg.from = from
	}

	if cfg.maxTracked <= 0 {
		return fmt.Errorf("max-tracked must be equal to or greater than 1")
	}

	if len(flg.to) > 0 {
		to, err := time.Parse(time.RFC3339Nano, flg.to)
		if err != nil {
			return err
		}
		cfg.to = to
	}

	if !slices.Contains([]string{"json", "table"}, cfg.format) {
		return fmt.Errorf("invalid format flag %s", cfg.format)
	}

	keyExists := cfg.key != ""
	topNExisits := cfg.topN != 0
	if topNExisits && !keyExists {
		return fmt.Errorf("invalid key/top pair")
	}

	inBuckets := strings.Split(flg.bucketEdges, ",")
	cfg.buckets = make([]float64, len(inBuckets))
	for i, edge := range inBuckets {
		n, err := strconv.ParseFloat(edge, 64)
		if err != nil {
			return err
		}
		cfg.buckets[i] = n
	}

	severity := strings.TrimSpace(flg.severity)
	if severity != "" {
		levels := strings.Split(severity, ",")
		cfg.levels = make([]logforge.Level, 0)
		for _, level := range levels {
			if len(strings.TrimSpace(level)) == 0 {
				continue
			}
			l, err := logforge.ParseLevel(level)
			if err != nil {
				return err
			}
			cfg.levels = append(cfg.levels, l)
		}
	}

	if len(strings.TrimSpace(flg.status)) > 0 {
		statusClasses := strings.Split(flg.status, ",")
		if len(statusClasses) == 1 {
			cfg.statusClass = statusClasses[0]
		}
		if len(statusClasses) > 1 {
			cfg.statuses = make([]int, len(statusClasses))
			for i, st := range statusClasses {
				n, err := strconv.Atoi(st)
				if err != nil {
					return err
				}
				cfg.statuses[i] = n
			}
		}
	}

	decoders := []string{"kv", "json", "clf", "auto"}
	if !slices.Contains(decoders, cfg.decoder) {
		return fmt.Errorf("invalid -decode value %s. use one of: kv, json, clf, auto", cfg.decoder)
	}
	return nil
}

func setRecordFilters(cfg config) logforge.Filter {
	flts := []logforge.Filter{}
	if len(cfg.levels) > 0 {
		flts = append(flts, logforge.FilterLevels(cfg.levels...))
	}

	if len(cfg.statuses) > 0 {
		flts = append(flts, logforge.FilterStatusClasses(cfg.statuses))
	}
	if len(cfg.statusClass) > 0 {
		flts = append(flts, logforge.FilterStatusClass(cfg.statusClass))
	}

	if len(cfg.fields) > 0 {
		for key, val := range cfg.fields {
			flts = append(flts, logforge.FilterField(key, val))
		}
	}

	if cfg.minLatency != nil {
		flts = append(flts, logforge.FilterMinLatency(float64(*cfg.minLatency)))
	}

	if cfg.maxLatency != nil {
		flts = append(flts, logforge.FilterMaxLatency(float64(*cfg.maxLatency)))
	}

	flts = append(flts, logforge.FilterTimeRange(cfg.from, cfg.to))

	return logforge.And(flts...)
}

func setAggregatorOptions(cfg config) []logforge.Option {
	opts := []logforge.Option{
		logforge.WithMaxTracked(cfg.maxTracked),
	}

	if len(cfg.buckets) > 0 {
		opts = append(opts, logforge.WithBuckets(cfg.buckets...))
	}

	offenderKey := strings.TrimSpace(cfg.key)
	if len(offenderKey) > 0 {
		opts = append(
			opts,
			logforge.WithTrackedField(offenderKey),
			logforge.WithOffenderField(offenderKey, logforge.And()),
		)
	}

	return opts
}
