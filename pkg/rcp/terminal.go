package rcp

import (
	"errors"
	"os"
	"sync"

	ui "github.com/gizak/termui/v3"
	tb "github.com/nsf/termbox-go"
	"golang.org/x/term"
)

// The terminal libraries share process-wide state.
var terminalMu sync.Mutex

type tui struct {
	events chan ui.Event
}

func (t *tui) Init() error {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("no interactive terminal")
	}
	if !terminalMu.TryLock() {
		return errors.New("terminal is already in use")
	}
	if err := ui.Init(); err != nil {
		terminalMu.Unlock()
		return err
	}
	return nil
}

func (t *tui) Close() {
	if t.events != nil {
		tb.Interrupt()
		for range t.events {
		}
		t.events = nil
	}
	ui.Close()
	terminalMu.Unlock()
}

func (*tui) TerminalDimensions() (int, int) { return ui.TerminalDimensions() }
func (*tui) Render(items ...ui.Drawable)    { ui.Render(items...) }

func (t *tui) PollEvents() <-chan ui.Event {
	if t.events != nil {
		return t.events
	}
	events := make(chan ui.Event, 1)
	t.events = events
	go func() {
		defer close(events)
		// termui's PollEvents has no stop operation. Use termbox's interrupt
		// to finish polling before restoring the terminal.
		for {
			event := tb.PollEvent()
			if event.Type == tb.EventInterrupt {
				return
			}
			if event.Type == tb.EventKey && event.Key == tb.KeyCtrlC {
				select {
				case events <- ui.Event{Type: ui.KeyboardEvent, ID: "<C-c>"}:
				default:
				}
			}
		}
	}()
	return events
}
