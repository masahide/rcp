package rcp

import (
	"context"
	"io"
	"sync/atomic"
	"time"
)

func copyBuffered(ctx context.Context, dst io.Writer, src io.Reader, bufSize, count int, stats *transferStats, interrupt func()) (int64, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	free := make(chan []byte, count)
	ready := make(chan []byte, count)
	for range count {
		free <- nil // Allocate a buffer only when this slot is first needed.
	}

	readResult := make(chan error, 1)
	go func() {
		err := readBuffers(ctx, src, bufSize, free, ready, stats)
		close(ready)
		readResult <- err
	}()

	size, err := writeBuffers(ctx, dst, free, ready, stats)
	if err != nil {
		cancel()
		interrupt()
	}
	readErr := <-readResult
	stats.queued.Store(0)
	if err != nil {
		return size, err
	}
	return size, readErr
}

func readBuffers(ctx context.Context, src io.Reader, bufSize int, free, ready chan []byte, stats *transferStats) error {
	for ctx.Err() == nil {
		var buf []byte
		select {
		case <-ctx.Done():
			return ctx.Err()
		case buf = <-free:
		}
		if buf == nil {
			buf = make([]byte, bufSize)
		}
		n, err := src.Read(buf)
		if n > 0 {
			stats.input.Add(uint64(n))
			stats.queued.Add(int64(n))
			select {
			case ready <- buf[:n]:
			case <-ctx.Done():
				stats.queued.Add(-int64(n))
				return ctx.Err()
			}
		} else {
			free <- buf
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return ctx.Err()
}

func writeBuffers(ctx context.Context, dst io.Writer, free, ready chan []byte, stats *transferStats) (int64, error) {
	var size int64
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return size, ctx.Err()
		case buf, ok := <-ready:
			if !ok {
				return size, nil
			}
			stats.queued.Add(-int64(len(buf)))
			n, err := dst.Write(buf)
			size += int64(n)
			stats.output.Add(uint64(n))
			if err != nil {
				return size, err
			}
			if n != len(buf) {
				return size, io.ErrShortWrite
			}
			free <- buf[:cap(buf)]
		}
	}
	return size, ctx.Err()
}

type transferStats struct {
	input  atomic.Uint64
	output atomic.Uint64
	queued atomic.Int64

	start                 time.Time
	previous              time.Time
	lastInput, lastOutput uint64
	metrics               Metrics
}

func newTransferStats() *transferStats {
	now := time.Now()
	return &transferStats{start: now, previous: now}
}

// snapshot is called by the dashboard while copying, and by the caller after
// the dashboard has stopped. The copy workers update only the atomic counters.
func (s *transferStats) snapshot() Metrics {
	now := time.Now()
	input, output := s.input.Load(), s.output.Load()
	elapsed := now.Sub(s.previous).Seconds()
	if elapsed > 0 && (input != s.lastInput || output != s.lastOutput || elapsed >= 1) {
		s.metrics.InputByteSec = uint64(float64(input-s.lastInput) / elapsed)
		s.metrics.OutputByteSec = uint64(float64(output-s.lastOutput) / elapsed)
		s.metrics.InputMaxByteSec = max(s.metrics.InputMaxByteSec, s.metrics.InputByteSec)
		s.metrics.OutputMaxByteSec = max(s.metrics.OutputMaxByteSec, s.metrics.OutputByteSec)
		s.previous, s.lastInput, s.lastOutput = now, input, output
	}
	s.metrics.Size = output
	if total := now.Sub(s.start).Seconds(); total > 0 {
		s.metrics.AvgByteSec = uint64(float64(output) / total)
	}
	s.metrics.BufferUsed = uint64(max(0, s.queued.Load()))
	s.metrics.BufferMaxUsed = max(s.metrics.BufferMaxUsed, s.metrics.BufferUsed)
	return s.metrics
}
