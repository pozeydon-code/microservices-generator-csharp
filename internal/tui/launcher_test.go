package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestLauncherNarrowValidationAndCancel(t *testing.T) {
	original := runTViewApplication
	t.Cleanup(func() { runTViewApplication = original })
	var got []LaunchSelection
	runTViewApplication = func(app *tview.Application, root tview.Primitive) error {
		screen := newTViewTestScreen()
		app.SetScreen(screen)
		screen.SetSize(55, 18)
		drawn := make(chan struct{}, 1)
		screen.afterShow = func() {
			select {
			case drawn <- struct{}{}:
			default:
			}
		}
		done := make(chan error, 1)
		go func() { done <- app.SetRoot(root, true).Run() }()
		defer func() { app.Stop(); <-done }()
		wait := func(want ...string) {
			t.Helper()
			timeout := time.NewTimer(3 * time.Second)
			defer timeout.Stop()
			for {
				select {
				case <-drawn:
					cells, _, _ := screen.GetContents()
					var b strings.Builder
					for _, cell := range cells {
						if len(cell.Runes) == 0 {
							b.WriteByte(' ')
						} else {
							b.WriteString(string(cell.Runes))
						}
					}
					frame := b.String()
					match := true
					for _, s := range want {
						match = match && strings.Contains(frame, s)
					}
					if match {
						return
					}
				case <-timeout.C:
					t.Fatalf("launcher did not show %q", want)
				}
			}
		}
		wait("microgen / Start", "Project action", "Open project", "Config file", "Output directory", "Open workspace", "Cancel")
		for _, event := range []*tcell.EventKey{tviewKey(tcell.KeyTAB), tviewKey(tcell.KeyEnd), tviewRune('x'), tviewKey(tcell.KeyTAB), tviewKey(tcell.KeyEnd), tviewRune('y'), tviewKey(tcell.KeyTAB), tviewKey(tcell.KeyEnter)} {
			app.QueueEvent(event)
		}
		wait("Fix the path", "microgen.jsonx", "outy", "Open workspace", "Cancel")
		for _, key := range []tcell.Key{tcell.KeyBacktab, tcell.KeyBacktab, tcell.KeyBacktab, tcell.KeyEnter, tcell.KeyDown, tcell.KeyEnter} {
			app.QueueEvent(tviewKey(key))
		}
		wait("Create project", "Create and open", "writes a new starter config", "microgen.jsonx", "outy")
		app.QueueEvent(tviewKey(tcell.KeyEscape))
		// Wait for Escape to stop the actual event loop before returning.
		select {
		case err := <-done:
			done <- err
			return err
		case <-time.After(3 * time.Second):
			t.Fatal("Escape did not stop launcher")
			return nil
		}
	}
	accepted, err := RunLauncher(func(selection LaunchSelection) error {
		got = append(got, selection)
		return errors.New("Fix the path")
	})
	if accepted || err != nil || len(got) != 1 || got[0] != (LaunchSelection{ConfigPath: "microgen.jsonx", OutputDir: "outy"}) {
		t.Fatalf("accepted=%t err=%v submissions=%+v", accepted, err, got)
	}
}
