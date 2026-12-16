package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"

	"github.com/orimdominic/logforge"
)

func processLogs(
	cfg *config,
	agg *logforge.Aggregator,
	shouldAddRecord logforge.Filter,
) error {
	scanners := []*bufio.Scanner{}

	if cfg.useStdin {
		scanners = append(scanners, bufio.NewScanner(os.Stdin))
	}

	if !cfg.useStdin {
		for _, fp := range cfg.filePaths {
			// #nosec G304 -- Input path is explicitly provided by the CLI user.
			f, err := os.Open(fp)
			if err != nil {
				return err
			}

			defer func() {
				_ = f.Close()
			}()

			scanners = append(scanners, bufio.NewScanner(f))
		}
	}

	var fInvWr *bufio.Writer
	if cfg.invalidOut != "" {
		// #nosec G304 -- Output path is explicitly provided by the CLI user.
		fInv, err := os.OpenFile(cfg.invalidOut, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if err != nil && cfg.invalidOut != "" {
			return err
		}

		defer func() {
			if fInv == nil {
				return
			}
			_ = fInv.Close()
		}()

		fInvWr = bufio.NewWriterSize(fInv, 64*1024)
	}

	for _, sc := range scanners {
		for sc.Scan() {
			line := sc.Bytes()

			rec, err := logforge.ParseLine(line)

			if errors.Is(err, logforge.ErrBlankLine) {
				agg.AddBlank()
				continue
			}

			if errors.Is(err, logforge.ErrInvalidLine) {
				agg.AddInvalid()
				var err error
				if cfg.invalidOut != "" {
					_, err = fInvWr.Write(line)
					if err != nil {
						return fmt.Errorf("error writing to %s: %w", cfg.invalidOut, err)
					}
					_, err = fInvWr.Write([]byte("\n"))
					if err != nil {
						fmt.Fprintln(os.Stderr, err)
					}
				}

				continue
			}

			if shouldAddRecord(rec) {
				agg.Add(rec)
			}
		}

		if cfg.invalidOut != "" {
			err := fInvWr.Flush()
			if err != nil {
				return fmt.Errorf("error writing to %s: %w", cfg.invalidOut, err)
			}
		}

		if sc.Err() != nil {
			return fmt.Errorf("unable to read line: %w", sc.Err())
		}
	}

	return nil
}
