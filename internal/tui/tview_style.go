package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Centralized palette for consistent modal and workspace styling.
// Derived from the selected artboard; intentionally avoids scattered color literals.
var (
	colorCanvas        = tcell.ColorDarkSlateGray
	colorRail          = tcell.ColorDefault
	colorPanel         = tcell.ColorDefault
	colorAccent        = tcell.ColorTeal
	colorAccentText    = tcell.ColorBlack
	colorBorder        = tcell.ColorTeal
	colorTitle         = tcell.ColorLightCyan
	colorTextPrimary   = tcell.ColorWhite
	colorTextSecondary = tcell.ColorGray
	colorTextMuted     = tcell.ColorGray
	colorWarning       = tcell.ColorYellow
	colorButtonBg      = tcell.ColorTeal
	colorButtonText    = tcell.ColorBlack
)

// applyPanelStyle sets consistent border and title styling for modals and panels.
func applyPanelStyle(p tview.Primitive, title string) {
	if f, ok := p.(interface {
		SetBorder(bool)
		SetBorderColor(tcell.Color)
		SetTitle(string)
		SetTitleAlign(int)
		SetTitleColor(tcell.Color)
	}); ok {
		f.SetBorder(true)
		f.SetBorderColor(colorBorder)
		f.SetTitle(title)
		f.SetTitleAlign(tview.AlignLeft)
		f.SetTitleColor(colorTitle)
	}
}

// applyTableStyle sets header and selection styling for manager tables.
func applyTableStyle(table *tview.Table) {
	table.SetBorder(false)
	table.SetSelectable(true, true)
	table.SetSelectedStyle(
		tcell.StyleDefault.
			Foreground(colorAccentText).
			Background(colorAccent).
			Bold(true),
	)
}

// applyFormStyle sets consistent form field and button styling.
func applyFormStyle(form *tview.Form) {
	form.SetBorder(false)
	form.SetFieldTextColor(colorTextPrimary)
	form.SetLabelColor(colorTitle)
	form.SetButtonTextColor(colorButtonText)
	form.SetButtonBackgroundColor(colorButtonBg)
}
