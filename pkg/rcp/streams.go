package rcp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
)

func (r *Rcp) openReader(ctx context.Context) (io.ReadCloser, error) {
	switch {
	case r.DummyInput > 0:
		r.InputName = "dummy input"
		r.TotalSize = r.DummyInput
		return io.NopCloser(&io.LimitedReader{R: zeroReader{}, N: r.DummyInput}), nil
	case r.Input != "":
		f, err := os.Open(r.Input)
		if err != nil {
			return nil, err
		}
		info, err := f.Stat()
		if err != nil {
			return nil, errors.Join(err, f.Close())
		}
		r.InputName = r.Input
		r.TotalSize = info.Size()
		return f, nil
	default:
		r.InputName = r.ListenAddr
		return accept(ctx, r.ListenAddr)
	}
}

func (r *Rcp) openWriter(ctx context.Context, reader io.ReadCloser) (io.WriteCloser, error) {
	switch {
	case r.DummyOutput:
		r.OutputName = "dummy output"
		return discardStream{}, nil
	case r.Output != "":
		r.OutputName = r.Output
		if input, ok := reader.(*os.File); ok {
			return createOutput(r.Output, input)
		}
		return os.Create(r.Output)
	default:
		r.OutputName = r.DialAddr
		return (&net.Dialer{}).DialContext(ctx, "tcp", r.DialAddr)
	}
}

func createOutput(path string, input *os.File) (*os.File, error) {
	inputInfo, err := input.Stat()
	if err != nil {
		return nil, err
	}
	output, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0o666)
	if err != nil {
		return nil, err
	}
	outputInfo, err := output.Stat()
	if err == nil {
		switch {
		case os.SameFile(inputInfo, outputInfo):
			err = errors.New("input and output refer to the same file")
		case outputInfo.Mode().IsRegular():
			err = output.Truncate(0)
		}
	}
	if err != nil {
		return nil, errors.Join(err, output.Close())
	}
	return output, nil
}

func accept(ctx context.Context, address string) (net.Conn, error) {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	defer func() { _ = listener.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = listener.Close() })
	defer stop()

	fmt.Printf("Listen: %s\n", listener.Addr())
	conn, err := listener.Accept()
	if ctx.Err() != nil {
		if conn != nil {
			_ = conn.Close()
		}
		return nil, ctx.Err()
	}
	return conn, err
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

type discardStream struct{}

func (discardStream) Write(p []byte) (int, error) { return io.Discard.Write(p) }
func (discardStream) Close() error                { return nil }
