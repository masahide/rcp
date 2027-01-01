package rcp

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"testing/iotest"
	"time"
)

func TestCopyBufferedReusesFullBuffers(t *testing.T) {
	payload := []byte("a full buffer follows a short first read")
	source := iotest.DataErrReader(bytes.NewReader(payload))
	first := true
	input := readerFunc(func(p []byte) (int, error) {
		if len(p) != 7 {
			return 0, errors.New("reused buffer is shorter than its capacity")
		}
		if first {
			first = false
			p = p[:1]
		}
		return source.Read(p)
	})
	var output bytes.Buffer
	stats := newTransferStats()

	n, err := copyBuffered(t.Context(), &output, input, 7, 1, stats, func() {})
	if err != nil || n != int64(len(payload)) || !bytes.Equal(output.Bytes(), payload) {
		t.Fatalf("copyBuffered = %d, %v, %q", n, err, output.Bytes())
	}
	if got := stats.snapshot(); got.Size != uint64(n) || got.BufferUsed != 0 {
		t.Fatalf("unexpected final metrics: %+v", got)
	}
}

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func TestCopyBufferedWritesDataBeforeReadError(t *testing.T) {
	failure := errors.New("read failed after data")
	input := readerFunc(func(p []byte) (int, error) { return copy(p, "last"), failure })
	var output bytes.Buffer
	n, err := copyBuffered(t.Context(), &output, input, 8, 2, newTransferStats(), func() {})
	if n != 4 || !errors.Is(err, failure) || output.String() != "last" {
		t.Fatalf("copyBuffered = %d, %v, %q", n, err, output.String())
	}
}

func TestCopyBufferedShortWriteInterruptsBlockedReader(t *testing.T) {
	reader, peer := net.Pipe()
	defer func() { _ = reader.Close() }()
	defer func() { _ = peer.Close() }()
	started := make(chan struct{})
	first := true
	input := readerFunc(func(p []byte) (int, error) {
		if first {
			first = false
			return copy(p, "first"), nil
		}
		close(started)
		return reader.Read(p)
	})

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		n, err := copyBuffered(ctx, writerFunc(func(p []byte) (int, error) {
			select {
			case <-started:
				return 2, nil
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		}), input, 8, 2, newTransferStats(), func() { _ = reader.Close() })
		if n != 2 {
			done <- errors.New("copy did not report the partially written bytes")
			return
		}
		done <- err
	}()

	select {
	case err := <-done:
		if !errors.Is(err, io.ErrShortWrite) {
			t.Fatalf("copyBuffered = %v, want io.ErrShortWrite", err)
		}
	case <-ctx.Done():
		t.Fatal("copy blocked after a short write")
	}
}
