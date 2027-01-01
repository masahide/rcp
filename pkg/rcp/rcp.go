package rcp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
)

// Rcp configures one transfer. Use separate instances for concurrent transfers.
type Rcp struct {
	MaxBufNum    int
	BufSize      int
	SingleThread bool
	DummyInput   int64
	DummyOutput  bool
	DialAddr     string
	Output       string
	Input        string
	ListenAddr   string
	*SpeedDashboard
}

// ErrInput indicates that no source was specified.
var ErrInput = errors.New("the source is not specified")

// ErrOutput indicates that no destination was specified.
var ErrOutput = errors.New("the destination is not specified")

// ReadWrite copies the configured input to the configured output.
func (r *Rcp) ReadWrite() (int64, error) {
	return r.ReadWriteContext(context.Background())
}

// ReadWriteContext copies the configured input to the configured output until
// the transfer finishes, an I/O error occurs, or ctx is canceled.
func (r *Rcp) ReadWriteContext(ctx context.Context) (size int64, err error) {
	dashboard := NewSpeedDashboard()
	r.SpeedDashboard = dashboard

	if err := r.validate(); err != nil {
		return 0, err
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	reader, err := r.openReader(ctx)
	if err != nil {
		return 0, fmt.Errorf("open input: %w", err)
	}
	writer, err := r.openWriter(ctx, reader)
	if err != nil {
		return 0, errors.Join(fmt.Errorf("open output: %w", err), reader.Close())
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var closeOnce sync.Once
	var closeErr error
	closeStreams := func() {
		closeOnce.Do(func() {
			closeErr = errors.Join(writer.Close(), reader.Close())
		})
	}
	stopClosing := context.AfterFunc(ctx, closeStreams)
	defer func() {
		stopClosing()
		closeStreams()
		err = errors.Join(err, closeErr)
	}()

	stats := newTransferStats()
	if r.SingleThread {
		size, err = io.Copy(writer, reader)
		stats.input.Store(uint64(size))
		stats.output.Store(uint64(size))
	} else {
		stopDashboard := dashboard.start(ctx, cancel, stats)
		size, err = copyBuffered(ctx, writer, reader, r.BufSize, r.MaxBufNum, stats, closeStreams)
		stopDashboard()
	}
	dashboard.Metrics = stats.snapshot()
	dashboard.updateTitle()

	if ctx.Err() != nil {
		return size, ctx.Err()
	}
	return size, err
}

func (r *Rcp) validate() error {
	switch {
	case r.DummyInput < 0:
		return errors.New("dummy input size cannot be negative")
	case r.DummyInput == 0 && r.Input == "" && r.ListenAddr == "":
		return ErrInput
	case !r.DummyOutput && r.Output == "" && r.DialAddr == "":
		return ErrOutput
	case !r.SingleThread && (r.BufSize <= 0 || r.MaxBufNum <= 0):
		return errors.New("buffer size and buffer count must be positive")
	default:
		return nil
	}
}
