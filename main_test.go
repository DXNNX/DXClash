// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package main

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("handle is invalid") }

// A windowed build writes to a console that is not there. The log file has
// to get the line anyway, which is what io.MultiWriter would not do.
func TestEveryWriterKeepsGoingPastAFailure(t *testing.T) {
	var file bytes.Buffer
	w := everyWriter{&file, failingWriter{}}

	n, err := w.Write([]byte("a log line\n"))
	if err != nil {
		t.Errorf("Write returned %v, want no error", err)
	}
	if n != len("a log line\n") {
		t.Errorf("Write reported %d bytes, want %d", n, len("a log line\n"))
	}
	if got := file.String(); got != "a log line\n" {
		t.Errorf("the file got %q, want the whole line", got)
	}
}

// The same line through io.MultiWriter is the bug this replaces: the
// failure stops it before the writers behind it.
func TestMultiWriterWouldLoseTheLine(t *testing.T) {
	var file bytes.Buffer
	if _, err := io.MultiWriter(failingWriter{}, &file).Write([]byte("x")); err == nil {
		t.Skip("io.MultiWriter no longer stops at a failing writer")
	}
	if file.Len() != 0 {
		t.Errorf("the file got %q; the test no longer describes io.MultiWriter", file.String())
	}
}

func TestEveryWriterIgnoresNilDestinations(t *testing.T) {
	var file bytes.Buffer
	if _, err := (everyWriter{nil, &file}).Write([]byte("y")); err != nil {
		t.Fatalf("Write returned %v", err)
	}
	if file.String() != "y" {
		t.Errorf("the file got %q, want %q", file.String(), "y")
	}
}
