package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type LaunchSelection struct {
	Create     bool
	ConfigPath string
	OutputDir  string
}

// RunLauncher keeps the form open when submit rejects a choice. It returns
// only after the launcher application exits; false means it was canceled.
func RunLauncher(submit func(LaunchSelection) error) (bool, error) {
	app := tview.NewApplication()
	palette := workspacePalette
	form := tview.NewForm()
	form.SetBackgroundColor(palette.canvas)
	form.SetBorderPadding(0, 0, 1, 1)
	form.SetLabelColor(palette.text).SetFieldTextColor(palette.text).SetFieldBackgroundColor(palette.rail)
	form.SetButtonStyle(tcell.StyleDefault.Foreground(palette.canvas).Background(palette.accent))
	form.SetButtonActivatedStyle(tcell.StyleDefault.Foreground(palette.canvas).Background(palette.focus))

	title := launcherText(" microgen / Start", palette.text)
	title.SetBackgroundColor(palette.band)
	intro := launcherText(" Open an existing JSON config or create a starter.", palette.text)
	hint := launcherText(" Relative paths use the current directory.", palette.muted)
	status := launcherText("", palette.focus)
	keys := launcherText(" Tab / Shift+Tab: focus   Enter: activate   Esc: cancel", palette.text)
	keys.SetBackgroundColor(palette.band)

	create, accepted := false, false
	cancel := func() { app.Stop() }
	config := tview.NewInputField().SetLabel("Config file").SetText("microgen.json").SetFieldWidth(54)
	output := tview.NewInputField().SetLabel("Output directory").SetText("out").SetFieldWidth(54)
	form.AddButton("Open workspace", func() {
		err := submit(LaunchSelection{Create: create, ConfigPath: config.GetText(), OutputDir: output.GetText()})
		if err != nil {
			status.SetText(" " + err.Error())
			status.ScrollToBeginning()
			return
		}
		accepted = true
		app.Stop()
	}).AddButton("Cancel", cancel)
	form.AddDropDown("Project action", []string{"Open project", "Create project"}, 0, func(_ string, index int) {
		create = index == 1
		label := "Open workspace"
		if create {
			label = "Create and open"
			status.SetText(" Create and open writes a new starter config.")
		} else {
			status.Clear()
		}
		form.GetButton(0).SetLabel(label)
	})
	form.AddFormItem(config).AddFormItem(output)
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape, tcell.KeyCtrlC:
			cancel()
			return nil
		}
		return event
	})

	root := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(title, 1, 0, false).
		AddItem(intro, 2, 0, false).
		AddItem(form, 8, 0, true).
		AddItem(hint, 1, 0, false).
		AddItem(status, 4, 0, false).
		AddItem(nil, 0, 1, false).
		AddItem(keys, 1, 0, false)
	root.SetBackgroundColor(palette.canvas)
	err := runTViewApplication(app, root)
	return accepted, err
}

func launcherText(text string, color tcell.Color) *tview.TextView {
	view := tview.NewTextView().SetText(text).SetTextColor(color).SetWordWrap(true).SetScrollable(false)
	view.SetBackgroundColor(workspacePalette.canvas)
	return view
}
