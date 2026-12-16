package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"slices"
	"strings"
	"time"
)

func main() {
	run(os.Args[1:])
}

func run(args []string) {
	cfg := &config{}
	err := parseFlags(cfg, args)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		os.Exit(2)
	}

	var wr io.WriteCloser
	if cfg.out == "-" {
		wr = os.Stdout
	} else {
		wr, err = os.OpenFile(cfg.out, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error opening file %s: %v", cfg.out, err)
			os.Exit(1)
		}

		defer func() {
			_ = wr.Close()
		}()
	}
	bufWr := bufio.NewWriterSize(wr, 1024*1024)

	// #nosec G404 -- The seeding is deliberate
	randomiser := rand.New(rand.NewSource(int64(cfg.seed)))
	p := pooler{
		count: cfg.nRecords,
		rand:  randomiser,
	}

	reqPaths := p.ReqPaths()
	userIDs := p.UserIDs()
	unicodesPhrases := p.UnicodePhrases()
	regions := p.Regions()

	nLines := cfg.nRecords +
		cfg.nRecords/cfg.nInvalidStep +
		cfg.nRecords/cfg.nBlankStep

	nValid := 0
	timestamp := cfg.startTime
	nBytesWritten := 0
	nLinesWritten := 0
	invalidLinesKV := map[string]int{}

	for i := range nLines {
		maxBytesReached := (cfg.nMinBytes > 0 && nBytesWritten >= cfg.nMinBytes)
		maxLinesReached := nLinesWritten == nLines
		if maxBytesReached || maxLinesReached {
			break
		}

		timestampStr := timestamp.Format("2006-01-02T15:04:05.000Z07:00")
		level := p.Levels()[randomiser.Intn(len(p.Levels()))]
		ips, ipWeigts := p.IPs()
		ipIndex, _ := slices.BinarySearch(ipWeigts, randomiser.Intn(100)+1)
		ip := ips[ipIndex]
		method := p.Methods()[randomiser.Intn(len(p.Methods()))]
		statuses, statusWeights := p.Statuses()
		statusIndex, _ := slices.BinarySearch(statusWeights, randomiser.Intn(90)+1)
		status := statuses[statusIndex]
		path := reqPaths[randomiser.Intn(len(reqPaths))]
		ltc := latency(i, cfg, randomiser)
		userID, region := extras(
			randomiser, userIDs, regions,
		)
		var unicodePhrase string
		if (i+1)%cfg.nUnicodeStep == 0 {
			unicodePhrase = unicodesPhrases[randomiser.Intn(len(unicodesPhrases))]
		}

		line := strings.TrimSpace(fmt.Sprintf(
			"%s %s ip=%s method=%s path=%s status=%d latency_ms=%.1f %s %s %s",
			timestampStr, level, ip, method, path, status, ltc, userID,
			unicodePhrase, region,
		))

		nb, err := fmt.Fprintf(bufWr, "%s\n", line)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			os.Exit(1)
		}
		nBytesWritten += nb

		isInvalidLine := (i+1)%cfg.nInvalidStep == 0
		if isInvalidLine {
			lines, names := p.InvalidLines()
			idx := randomiser.Intn(len(lines))
			invalidLinesKV[names[idx]]++
			timestamp = timestamp.Add(time.Millisecond * time.Duration(randomiser.Intn(50)+1))
			timestampStr = timestamp.Format("2006-01-02T15:04:05.000Z07:00")
			l := strings.Replace(lines[idx], "[timestamp]", timestampStr, 1)
			nb, err := fmt.Fprintf(bufWr, "%s\n", l)
			if err != nil {
				fmt.Fprint(os.Stderr, err)
				os.Exit(1)
			}
			nBytesWritten += nb
			nLinesWritten++
		}

		isBlankLine := (i+1)%cfg.nBlankStep == 0
		if isBlankLine {
			nb, err := bufWr.WriteString("\n")
			if err != nil {
				fmt.Fprint(os.Stderr, err)
				os.Exit(1)
			}
			nBytesWritten += nb
			nLinesWritten++
		}

		timestamp = timestamp.Add(time.Millisecond * time.Duration(randomiser.Intn(50)+1))
		nValid++
		nLinesWritten++
	}

	err = bufWr.Flush()
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		os.Exit(1)
	}

	_, lineNames := p.InvalidLines()
	for _, name := range lineNames {
		_, ok := invalidLinesKV[name]
		if ok {
			continue
		}
		invalidLinesKV[name] = 0
	}
	jsonStr, err := json.Marshal(invalidLinesKV)
	if err != nil {
		fmt.Fprint(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Fprint(os.Stderr, string(jsonStr))
}

func extras(
	randomiser *rand.Rand,
	userIDs []string,
	regions []string,
) (string, string) {
	var userID, region string

	if randomiser.Intn(100) < 80 {
		userID = userIDs[randomiser.Intn(len(userIDs))]
	}
	if randomiser.Intn(100) < 20 {
		region = regions[randomiser.Intn(len(regions))]
	}

	return userID, region
}

func latency(i int, cfg *config, randomiser *rand.Rand) float64 {
	var latency float64
	isSlowLine := (i+1)%cfg.nSlowStep == 0
	switch {
	case isSlowLine:
		latency = (randomiser.Float64() + 1) * 1000
	case randomiser.Intn(100) < 99:
		latency = (randomiser.Float64()) * float64(randomiser.Intn(500))
	default:
		latency = (randomiser.Float64() + 1) * 1000
	}
	return latency
}
