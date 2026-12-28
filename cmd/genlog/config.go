package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"
)

type config struct {
	seed         int
	nRecords     int
	nMinBytes    int
	start        string
	startTime    time.Time
	out          string
	nInvalidStep int
	nBlankStep   int
	nUnicodeStep int
	nSlowStep    int
}

func parseFlags(cfg *config, args []string) error {
	fs := flag.NewFlagSet("genlog", flag.ContinueOnError)

	fs.IntVar(&cfg.seed, "seed", 42, "Source of randomness")
	fs.IntVar(&cfg.nRecords, "records", 1_000_000, "Number of valid records")
	fs.IntVar(&cfg.nMinBytes, "bytes", 0, "Next generated line should be the last line after this size")
	fs.StringVar(&cfg.start, "start", "2026-11-27T08:15:01.104Z", "Timestamp of the first line (RFC3339Nano)")
	fs.StringVar(&cfg.out, "out", "-", "Where to write the logs to")
	fs.IntVar(&cfg.nInvalidStep, "invalid-every", 997, "One invalid line every N lines")
	fs.IntVar(&cfg.nBlankStep, "blank-every", 4999, "One blank line every N lines")
	fs.IntVar(&cfg.nUnicodeStep, "unicode-every", 139, "One quoted unicode value every N lines")
	fs.IntVar(&cfg.nSlowStep, "slow-every", 97, "One latency above 1000 ms every N lines")

	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		os.Exit(0)
	}
	if err != nil {
		return fmt.Errorf("unable to parse CLI arguments: %w", err)
	}

	cfg.startTime, err = time.Parse(time.RFC3339Nano, cfg.start)
	if err != nil {
		return fmt.Errorf("invalid `start` argument: %w", err)
	}

	if cfg.nInvalidStep == 0 {
		return fmt.Errorf("invalid `-invalid-every` argument")
	}

	if cfg.nBlankStep == 0 {
		return fmt.Errorf("invalid `--blank-every` argument")
	}

	if cfg.nUnicodeStep == 0 {
		return fmt.Errorf("invalid `--unicode-every` argument")
	}

	if cfg.nSlowStep == 0 {
		return fmt.Errorf("invalid `--slow-every` argument")
	}

	return nil
}
