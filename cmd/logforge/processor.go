package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"

	"github.com/orimdominic/logforge"
)

type outFileWriter struct {
	wr   *bufio.Writer
	path string
}

func processLogSource(
	src io.Reader, invFileWr *outFileWriter,
	agg *logforge.Aggregator, shouldAddRecord logforge.Filter,
	decoder string,
) error {
	sc := bufio.NewScanner(src)
	dec := logforge.NewDecoder(decoder)
	for sc.Scan() {
		var err error
		line := sc.Bytes()
		rec, err := dec.Decode(line)

		if errors.Is(err, logforge.ErrBlankLine) {
			agg.AddBlank()
			continue
		}

		if errors.Is(err, logforge.ErrInvalidLine) {
			agg.AddInvalid()
		}
		if invFileWr != nil && errors.Is(err, logforge.ErrInvalidLine) {
			_, err = invFileWr.wr.WriteString(string(line) + "\n")
		}
		if err != nil && !errors.Is(err, logforge.ErrInvalidLine) {
			return fmt.Errorf("error writing to %s\n%w", invFileWr.path, err)
		}

		if err != nil || !shouldAddRecord(rec) {
			continue
		}

		if err = agg.Add(rec); err != nil {
			return fmt.Errorf("error adding record\n%w", err)
		}
	}

	if sc.Err() != nil {
		return fmt.Errorf("unable to read line\n%w", sc.Err())
	}

	var err error
	if invFileWr != nil {
		err = invFileWr.wr.Flush()
	}
	if err != nil && invFileWr != nil {
		return fmt.Errorf("error writing to %s\n%w", invFileWr.path, err)
	}

	return nil
}
