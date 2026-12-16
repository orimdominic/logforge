package main

import (
	"errors"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/orimdominic/logforge"
)

func TestInvalidLines(t *testing.T) {
	// #nosec G404 -- non-security randomiser
	randomiser := rand.New(rand.NewSource(int64(1)))
	p := pooler{
		count: 0,
		rand:  randomiser,
	}
	invLines, _ := p.InvalidLines()
	timeStr := time.Now().Format(time.RFC3339Nano)
	for _, line := range invLines {
		l := strings.Replace(line, "[timestamp]", timeStr, 1)
		_, err := logforge.ParseLine([]byte(l))
		if !errors.Is(err, logforge.ErrInvalidLine) {
			t.Errorf("want ErrInvalidLine; got %v", err)
		}
	}
}
