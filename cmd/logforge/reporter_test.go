package main

import (
	"bytes"
	"testing"
)

func TestWriteReport(t *testing.T) {
	bb := &bytes.Buffer{}
	want := "buffer"
	err := writeReport(bb, want)
	if err != nil {
		t.Error(err)
	}
	if bb.String() != want {
		t.Errorf("want %s; got %s", want, bb.String())
	}
}
