package main

import (
	"fmt"
	"io"
	"os"

	"github.com/orimdominic/logforge"
)

func main() {
	report, out, exitCode, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitCode)
	}

	var wr io.WriteCloser
	if out == "-" {
		wr = os.Stdout
	} else {
		// #nosec G304,G703 -- Output path is intentionally provided by the CLI user.
		wr, err = os.OpenFile(out, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error opening file %s: %v", out, err)
			os.Exit(1)
		}

		defer func() {
			_ = wr.Close()
		}()
	}

	err = writeReport(wr, report)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) (string, string, int, error) {
	flg := &flagsConfig{}
	err := parseArgs(flg, args)
	if err != nil {
		return "", "", 2, err
	}

	cfg := &config{}
	err = parseFlagsConfig(flg, cfg)
	if err != nil {
		return "", "", 2, err
	}

	shouldAddRecord := setRecordFilters(cfg)
	opts := setAggregatorOptions(cfg)
	agg := logforge.NewAggregator(opts...)
	err = processLogs(cfg, agg, shouldAddRecord)
	if err != nil {
		return "", "", 1, err
	}

	out, err := report(cfg, agg)
	if err != nil {
		return "", "", 1, err
	}

	return out, cfg.out, 0, nil
}
