package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/orimdominic/logforge"
)

func main() {
	var err error
	agg := &logforge.Aggregator{}
	cfg, exitCode, err := run(os.Args[1:], agg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitCode)
	}

	wr := os.Stdout
	if cfg.out != "-" {
		// #nosec 302 -- Output path is intentionally provided by the CLI user.
		wr, err = os.OpenFile(cfg.out, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening file %s\n%v", cfg.out, err)
		os.Exit(1)
	}

	err = writeReport(wr, agg, cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if cfg.out == "-" {
		os.Exit(0)
	}

	if err := wr.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "error closing -o file\n%v", err)
		os.Exit(1)
	}
}

func run(args []string, inAgg *logforge.Aggregator) (config, int, error) {
	flg := flagsConfig{}
	err := parseArgs(&flg, args)
	if err != nil {
		return config{}, 2, err
	}

	cfg := config{}
	err = parseFlagsConfig(&flg, &cfg)
	if err != nil {
		return cfg, 2, err
	}

	shouldAddRecord := setRecordFilters(cfg)
	opts := setAggregatorOptions(cfg)
	agg := logforge.NewAggregator(opts...)
	var invOutWr *outFileWriter

	if cfg.invalidOut != "" {
		// #nosec G304 -- Output path is explicitly provided by the CLI user.
		fInv, err := os.OpenFile(cfg.invalidOut, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if err != nil && cfg.invalidOut != "" {
			return cfg, 1, fmt.Errorf("unable to open file %s\n%w", cfg.invalidOut, err)
		}

		defer func() {
			if fInv == nil {
				return
			}
			_ = fInv.Close()
		}()

		fInvWr := bufio.NewWriterSize(fInv, 64*1024)
		invOutWr = &outFileWriter{
			wr:   fInvWr,
			path: cfg.invalidOut,
		}
	}

	if cfg.useStdin {
		err := processLogSource(
			os.Stdin, invOutWr, agg,
			shouldAddRecord, cfg.decoder,
		)
		if err != nil {
			return cfg, 1, err
		}
		*inAgg = *agg
		return cfg, 0, nil
	}

	for _, fp := range cfg.filePaths {
		// #nosec G304 -- Output path is explicitly provided by the CLI user.
		src, err := os.Open(fp)
		if err != nil {
			return cfg, 1, fmt.Errorf("unable to open file %s\n%w", fp, err)
		}

		err = processLogSource(
			src, invOutWr, agg,
			shouldAddRecord, cfg.decoder,
		)
		if err != nil {
			return cfg, 1, err
		}
		err = src.Close()
		if err != nil {
			return cfg, 1, err
		}
	}

	*inAgg = *agg
	return cfg, 0, nil
}

func writeReport(wr io.Writer, agg *logforge.Aggregator, cfg config) error {
	rep := reporter{
		report: srcReport{
			agg.Report(),
			agg.TopN(cfg.key, cfg.topN),
		},
	}

	if cfg.format == "json" {
		return rep.Json(wr)
	}

	return rep.Table(wr, cfg.key)
}
