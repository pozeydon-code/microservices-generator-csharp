package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/pozeydon-code/microservices-generator-csharp/internal/application"
)

func TestTViewGenerationKeepsEditorFocus(t *testing.T) {
	for _, scenario := range []struct {
		name       string
		openEditor bool
	}{
		{"editor open", true},
		{"no editor", false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			plan := application.GenerationPlan{Config: application.ConfigSummary{SolutionName: "Commerce", Services: []application.ServiceSummary{{Name: "Catalog", Entities: []application.EntitySummary{{Name: "Product"}}}}}}
			release := make(chan struct{})
			defer func() {
				select {
				case <-release:
				default:
					close(release)
				}
			}()
			const output = "/workspace/commerce/generated"
			var saved []application.FieldSettings
			ui := newTViewUI(plan, application.GenerateRequest{}, nil, func(application.GenerateRequest) (application.GenerateResult, error) {
				<-release
				return application.GenerateResult{Plan: plan, OutputDir: output}, nil
			}, nil, nil, nil, func(_ application.GenerateRequest, settings application.FieldSettings) (application.UpdateFieldSettingsResult, error) {
				saved = append(saved, settings)
				return application.UpdateFieldSettingsResult{Plan: plan}, nil
			})
			completed := make(chan func(), 1)
			ui.queueUpdateDraw = func(update func()) { completed <- update }
			screen := tcell.NewSimulationScreen("")
			send := runTViewTest(t, ui, 80, 24, screen)
			send(tviewRune('g'), tviewRune('g'), tviewKey(tcell.KeyEscape))
			send(tviewKey(tcell.KeyTAB), tviewKey(tcell.KeyTAB), tviewKey(tcell.KeyTAB))
			if ui.focus != tviewFocusActions || !ui.generating {
				t.Fatal("expected actions focused while generation runs")
			}
			if scenario.openEditor {
				send(tviewKey(tcell.KeyEnter), tviewRune('a'))
				if !ui.editOpen {
					t.Fatal("expected open Fields during generation")
				}
			}
			current := ui.app.GetFocus()
			close(release)
			select {
			case update := <-completed:
				ui.app.QueueUpdateDraw(update)
			case <-time.After(3 * time.Second):
				t.Fatal("generation did not queue its result")
			}
			send()
			if ui.generating || ui.screen != tviewScreenResult || len(saved) != 0 {
				t.Fatalf("completion did not open Result without saving: generating=%t screen=%v saves=%d", ui.generating, ui.screen, len(saved))
			}
			if scenario.openEditor {
				if !ui.editOpen || ui.app.GetFocus() != current {
					t.Fatalf("completion moved focus out of editor: was %p, now %p", current, ui.app.GetFocus())
				}
				send(tviewRune('a'), tviewKey(tcell.KeyCtrlS), tviewKey(tcell.KeyEscape))
				if len(saved) != 1 || saved[0].ServiceName != "Catalog" || saved[0].EntityName != "Product" || len(saved[0].Fields) != 2 {
					t.Fatalf("editor did not retain its draft and keyboard target: %+v", saved)
				}
			}
			if ui.editOpen || ui.app.GetFocus() != ui.detail || !strings.Contains(previewScreenText(screen), output) {
				t.Fatal("expected visible, focused Result details after completion and any editor close")
			}
		})
	}
}
