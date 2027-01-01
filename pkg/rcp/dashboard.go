package rcp

import (
	"context"
	"fmt"
	"time"

	"github.com/dustin/go-humanize"
	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

// UIIface allows the dashboard to use an alternative terminal implementation.
type UIIface interface {
	Init() error
	Close()
	TerminalDimensions() (int, int)
	Render(items ...ui.Drawable)
	PollEvents() <-chan ui.Event
}

// SpeedDashboard displays transfer metrics and keeps the latest summary.
type SpeedDashboard struct {
	UIIface
	InputName    string
	OutputName   string
	ProgressSize int
	TotalSize    int64

	Title    *widgets.Paragraph
	Output   *widgets.Sparkline
	Input    *widgets.Sparkline
	Buffer   *widgets.Sparkline
	Progress *widgets.Gauge
	Buffers  *widgets.SparklineGroup
	Speeds   *widgets.SparklineGroup
	Metrics
	Ch chan Metrics
}

// Metrics records progress, transfer rates, and bytes waiting to be written.
type Metrics struct {
	Size             uint64
	AvgByteSec       uint64
	InputByteSec     uint64
	InputMaxByteSec  uint64
	OutputByteSec    uint64
	OutputMaxByteSec uint64
	BufferUsed       uint64
	BufferMaxUsed    uint64
}

func (s *SpeedDashboard) updateTitle() {
	progress := humanize.Comma(int64(s.Size)) + " bytes"
	if s.TotalSize > 0 {
		progress = fmt.Sprintf("%s / %s bytes", humanize.Comma(int64(s.Size)), humanize.Comma(s.TotalSize))
	}
	s.Progress.Title = fmt.Sprintf("Progress: %s, average: %s/s", progress, humanize.Bytes(s.AvgByteSec))
	s.Input.Title = fmt.Sprintf("Input [%s]: %s/s (max: %s/s)",
		s.InputName, humanize.Bytes(s.InputByteSec), humanize.Bytes(s.InputMaxByteSec))
	s.Output.Title = fmt.Sprintf("Output [%s]: %s/s (max: %s/s)",
		s.OutputName, humanize.Bytes(s.OutputByteSec), humanize.Bytes(s.OutputMaxByteSec))
	s.Buffer.Title = fmt.Sprintf("Buffer used: %s (max: %s)",
		humanize.Bytes(s.BufferUsed), humanize.Bytes(s.BufferMaxUsed))
	s.Progress.Percent = 0
	if s.TotalSize > 0 {
		s.Progress.Percent = int(min(1, float64(s.Size)/float64(s.TotalSize)) * 100)
	}
}

// NewSpeedDashboard constructs a dashboard with the default terminal UI.
func NewSpeedDashboard() *SpeedDashboard {
	s := &SpeedDashboard{
		UIIface:      &tui{},
		ProgressSize: 3,
		Title:        widgets.NewParagraph(),
		Output:       widgets.NewSparkline(),
		Input:        widgets.NewSparkline(),
		Buffer:       widgets.NewSparkline(),
		Progress:     widgets.NewGauge(),
		Ch:           make(chan Metrics, 10),
	}
	s.Title.Text = "Press Ctrl+C to quit"
	s.Title.Border = false
	s.Progress.BarColor = ui.ColorGreen
	s.Progress.TitleStyle.Fg = ui.ColorCyan
	s.Input.LineColor = ui.ColorGreen
	s.Output.LineColor = ui.ColorRed
	s.Buffer.LineColor = ui.ColorYellow
	s.Speeds = widgets.NewSparklineGroup(s.Input, s.Output)
	s.Speeds.Title = "Speed"
	s.Buffers = widgets.NewSparklineGroup(s.Buffer)
	s.Buffers.Title = "Buffer used"
	return s
}

func (s *SpeedDashboard) render() {
	width, height := s.TerminalDimensions()
	progressHeight := max(3, s.ProgressSize)
	chartHeight := height - 1 - progressHeight
	if width < 3 || chartHeight < 10 {
		return
	}
	bufferHeight := max(4, chartHeight/3)
	bufferY := 1 + chartHeight - bufferHeight
	progressY := 1 + chartHeight

	s.Title.SetRect(0, 0, width, 1)
	s.Speeds.SetRect(0, 1, width, bufferY)
	s.Buffers.SetRect(0, bufferY, width, progressY)
	s.Progress.SetRect(0, progressY, width, height)
	s.Input.MaxHeight = (bufferY-3)/2 - 1
	s.Output.MaxHeight = (bufferY-2)/2 - 1
	s.Buffer.MaxHeight = bufferHeight - 3

	addSample(s.Input, width-2, s.InputByteSec)
	addSample(s.Output, width-2, s.OutputByteSec)
	addSample(s.Buffer, width-2, s.BufferUsed)
	s.updateTitle()
	s.Render(s.Title, s.Progress, s.Speeds, s.Buffers)
}

func addSample(line *widgets.Sparkline, limit int, value uint64) {
	line.Data = append(line.Data, float64(value))
	if len(line.Data) > limit {
		line.Data = line.Data[len(line.Data)-limit:]
	}
}

func (s *SpeedDashboard) start(ctx context.Context, cancelTransfer context.CancelFunc, stats *transferStats) func() {
	ctx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		// The transfer continues if a terminal is unavailable.
		_ = s.run(ctx, stats, cancelTransfer)
	}()
	return func() {
		stop()
		<-done
	}
}

// Run displays metrics from Ch until ctx expires or the user presses Ctrl+C.
func (s *SpeedDashboard) Run(ctx context.Context) error {
	return s.run(ctx, nil, func() {})
}

func (s *SpeedDashboard) run(ctx context.Context, stats *transferStats, onInterrupt func()) error {
	if ctx.Err() != nil {
		return nil
	}
	if err := s.Init(); err != nil {
		return err
	}
	defer s.Close()

	metrics, events := s.Ch, s.PollEvents()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-events:
			if !ok {
				return nil
			}
			if event.ID == "<C-c>" {
				onInterrupt()
				return nil
			}
		case sample, ok := <-metrics:
			if !ok {
				metrics = nil
				continue
			}
			s.Metrics = sample
		case <-ticker.C:
			if stats != nil {
				s.Metrics = stats.snapshot()
			}
			s.render()
		}
	}
}
