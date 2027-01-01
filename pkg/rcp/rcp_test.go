package rcp

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReadWriteDummyInput(t *testing.T) {
	for _, single := range []bool{false, true} {
		name := "buffered"
		if single {
			name = "single"
		}
		t.Run(name, func(t *testing.T) {
			const size = 1027
			path := filepath.Join(t.TempDir(), "received")
			r := Rcp{SingleThread: single, BufSize: 32, MaxBufNum: 2, DummyInput: size, Output: path}
			n, err := r.ReadWriteContext(t.Context())
			if err != nil || n != size || r.Size != size {
				t.Fatalf("transfer = %d, %v, metrics = %+v", n, err, r.Metrics)
			}
			got, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(got, make([]byte, size)) {
				t.Fatalf("output length = %d, error = %v", len(got), err)
			}
		})
	}
}

func TestReadWritePreservesFileWhenPathsMatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input")
	const original = "contents"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	r := Rcp{SingleThread: true, Input: path, Output: path}
	if _, err := r.ReadWriteContext(t.Context()); err == nil {
		t.Fatal("same-file transfer succeeded")
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != original {
		t.Fatalf("input = %q, %v", got, err)
	}
}

func TestReadWriteCancelsListenerWithoutCreatingOutput(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	path := filepath.Join(t.TempDir(), "received")
	r := Rcp{ListenAddr: "127.0.0.1:0", Output: path, BufSize: 1, MaxBufNum: 1}
	if _, err := r.ReadWriteContext(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("accept = %v, want deadline exceeded", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("output exists or cannot be checked: %v", err)
	}
}
