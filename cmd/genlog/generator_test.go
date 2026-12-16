package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeterminism(t *testing.T) {
	files := []string{
		filepath.Join(t.TempDir(), "1.log"),
		filepath.Join(t.TempDir(), "2.log"),
	}

	for _, fp := range files {
		// #nosec G304 -- path is created inside t.TempDir().
		_, err := os.Create(fp)
		if err != nil {
			t.Fatal(err)
		}
		run([]string{
			"-out", fp,
			"-records", "10",
			"-seed", "1",
		})
	}

	bb1, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	bb2, err := os.ReadFile(files[1])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bb1, bb2) {
		t.Error("unequal file bytes")
	}
}

func TestLineTypeCounts(t *testing.T) {
	fp := filepath.Join(t.TempDir(), "out.log")
	inArgs := []string{
		"-records", "10",
		"-invalid-every", "2",
		"-blank-every", "2",
		"-seed", "1",
		"-out", fp,
	}
	run(inArgs)

	// #nosec G204 -- fixed go run command with a test-owned file path
	cmd := exec.CommandContext(
		context.Background(),
		"go", "run", "./cmd/logforge", fp,
	)
	cmd.Dir = "../.."
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("pipeline failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	wants := []string{"total=10", "invalid=5", "blank=5"}
	for _, want := range wants {
		if !strings.Contains(lines[0], want) {
			t.Errorf("%s does not have %s", lines[0], want)
		}
	}
}

func TestLineCount(t *testing.T) {
	fp := filepath.Join(t.TempDir(), "out.log")
	// #nosec G304 -- path is created inside t.TempDir().
	_, err := os.Create(fp)
	if err != nil {
		t.Fatal(err)
	}
	run([]string{
		"-out", fp,
		"-records", "10",
		"-invalid-every", "2",
		"-blank-every", "2",
		"-seed", "1",
	})

	// #nosec G304 -- path is created inside t.TempDir().
	bb, err := os.ReadFile(fp)
	if err != nil {
		t.Fatal(err)
	}
	got := bytes.Count(bb, []byte("\n"))
	wantTotal := 10 + 10/2 + 10/2

	if got != wantTotal {
		t.Errorf("want: %d; got: %d", wantTotal, got)
	}
}
