package tui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/pozeydon-code/microservices-generator-csharp/internal/application"
	"github.com/rivo/tview"
)

// Keep identity separate from table row positions; plan refresh can reorder rows.
type workspaceSelection struct{ service, entity string }

func savedWorkspaceName(rows []tviewManagerRow, original string) string {
	if original != "" {
		for _, row := range rows {
			if row.original == original && !row.deleted {
				return strings.TrimSpace(row.name)
			}
		}
	}
	return ""
}

type workspaceDashboard struct {
	*tview.Flex
	body, rail *tview.Flex
	properties *tview.Flex
	actions    *tview.Table
}

func (dashboard *workspaceDashboard) Draw(screen tcell.Screen) {
	_, _, width, _ := dashboard.GetRect()
	railWidth := 24
	if width >= 140 {
		railWidth = 34
	}
	dashboard.body.ResizeItem(dashboard.rail, min(railWidth, width/2), 0)
	actionRows := 0
	if dashboard.actions.GetColumnCount() > 0 {
		actionRows = 1
	}
	dashboard.properties.ResizeItem(dashboard.actions, actionRows, 0)
	dashboard.Flex.Draw(screen)
}

var workspacePalette = struct{ canvas, rail, band, text, muted, accent, divider, focus tcell.Color }{
	canvas: tcell.NewHexColor(0x0b161e), rail: tcell.NewHexColor(0x122631), band: tcell.NewHexColor(0x19323e),
	text: tcell.NewHexColor(0xe2edf2), muted: tcell.NewHexColor(0xa5bdc8), accent: tcell.NewHexColor(0x91e2ec),
	divider: tcell.NewHexColor(0x51909b), focus: tcell.NewHexColor(0xffdc8b),
}

func workspaceText(background tcell.Color, inset int) *tview.TextView {
	view := tview.NewTextView().SetDynamicColors(true).SetTextColor(workspacePalette.text).SetWrap(false)
	view.SetBackgroundColor(background).SetBorderPadding(0, 0, inset, inset)
	return view
}

func workspaceTable(background tcell.Color, rows, columns bool) *tview.Table {
	table := tview.NewTable().SetSelectable(rows, columns)
	table.SetBackgroundColor(background).SetBorderPadding(0, 0, 1, 1)
	return table.SetSelectedStyle(tcell.StyleDefault.Foreground(workspacePalette.canvas).Background(workspacePalette.accent).Bold(true))
}

func (ui *tviewUI) buildWorkspace() *workspaceDashboard {
	p := workspacePalette
	ui.header, ui.mode = workspaceText(p.band, 1), workspaceText(p.band, 1).SetTextAlign(tview.AlignRight)
	header := tview.NewFlex().AddItem(ui.header, 0, 1, false).AddItem(ui.mode, 18, 0, false)
	ui.sidebar = workspaceTable(p.band, false, true)
	for column, route := range tviewRoutes {
		label := route.label
		switch route.screen {
		case tviewScreenValueObjects:
			label = "Values"
		case tviewScreenRelationships:
			label = "Relations"
		}
		ui.sidebar.SetCell(0, column, tview.NewTableCell(label).SetTextColor(p.muted).SetClickedFunc(func() bool {
			ui.open(route.screen)
			return true
		}))
	}
	ui.sidebar.SetSeparator(' ').SetSelectedFunc(func(_, column int) { ui.open(tviewRoutes[column].screen) })

	ui.tree = workspaceTable(p.rail, true, false)
	ui.treeHeading, ui.detailHeading = workspaceText(p.rail, 1), workspaceText(p.canvas, 2)
	rail := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(ui.treeHeading, 1, 0, false).AddItem(ui.tree, 0, 1, true)
	ui.detail = workspaceText(p.canvas, 2).SetWrap(true).SetWordWrap(true).SetScrollable(true)
	ui.actions = workspaceTable(p.canvas, false, true).SetSelectedFunc(ui.activateWorkspaceAction)
	ui.actions.SetBorderPadding(0, 0, 2, 2)
	properties := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(ui.detailHeading, 1, 0, false).
		AddItem(ui.detail, 0, 1, true).AddItem(ui.actions, 1, 0, false)
	ui.previewInfo = workspaceText(p.canvas, 2).SetWrap(true).SetWordWrap(true).SetScrollable(true)
	ui.files = workspaceTable(p.canvas, true, false).SetFixed(1, 0)
	ui.files.SetBorderPadding(0, 0, 2, 2)
	ui.workspace = tview.NewPages().AddPage("detail", properties, true, true).AddPage("preview",
		tview.NewFlex().SetDirection(tview.FlexRow).AddItem(ui.detailHeading, 1, 0, false).
			AddItem(ui.previewInfo, 4, 0, false).AddItem(ui.files, 0, 1, true), true, false)
	body := tview.NewFlex().AddItem(rail, 24, 0, true).AddItem(workspaceDivider{tview.NewBox()}, 1, 0, false).AddItem(ui.workspace, 0, 1, false)
	ui.footer = workspaceText(p.band, 0)
	dashboard := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).AddItem(ui.sidebar, 1, 0, true).
		AddItem(body, 0, 1, false).AddItem(ui.footer, 2, 0, false)
	return &workspaceDashboard{Flex: dashboard, body: body, rail: rail, properties: properties, actions: ui.actions}
}

type workspaceDivider struct{ *tview.Box }

func (divider workspaceDivider) Draw(screen tcell.Screen) {
	x, y, _, h := divider.GetRect()
	style := tcell.StyleDefault.Foreground(workspacePalette.divider).Background(workspacePalette.rail)
	for row := y; row < y+h; row++ {
		screen.SetContent(x, row, '│', nil, style)
	}
}

func (ui *tviewUI) renderFocusChrome() {
	heading := func(view *tview.TextView, title string, focused bool) {
		color, prefix := workspacePalette.muted, "  "
		if focused {
			color, prefix = workspacePalette.focus, "▸ "
		}
		view.SetTextColor(color).SetText("[::b]" + prefix + title)
	}
	ui.sidebar.Select(0, int(ui.screen))
	ui.sidebar.SetSelectedStyle(ui.workspaceSelectionStyle(tviewFocusSidebar))
	ui.actions.SetSelectedStyle(ui.workspaceSelectionStyle(tviewFocusActions))
	ui.files.SetSelectedStyle(ui.workspaceSelectionStyle(tviewFocusFiles))
	heading(ui.treeHeading, "Solution tree", ui.focus == tviewFocusTree)
	title := ui.screenTitle()
	if ui.screen == tviewScreenOverview || ui.screen == tviewScreenEntities {
		title = "Properties"
	}
	if ui.screen == tviewScreenPreview {
		title = "Plan details"
	}
	heading(ui.detailHeading, title, ui.focus == tviewFocusDetails || ui.focus == tviewFocusPreviewInfo)
}

func (ui *tviewUI) workspaceSelectionStyle(panel tviewFocusPanel) tcell.Style {
	p := workspacePalette
	if ui.focus == panel {
		return tcell.StyleDefault.Foreground(p.canvas).Background(p.focus).Bold(true)
	}
	return tcell.StyleDefault.Foreground(p.canvas).Background(p.accent).Bold(true)
}

func (ui *tviewUI) renderActions() {
	_, selected := ui.actions.GetSelection()
	ui.actions.Clear()
	add := func(label string, invoke func()) {
		ui.actions.SetCell(0, ui.actions.GetColumnCount(), tview.NewTableCell("[ "+label+" ]").
			SetTextColor(workspacePalette.accent).SetReference(invoke))
	}
	switch ui.screen {
	case tviewScreenOverview, tviewScreenEntities:
		if ui.selection.entity != "" {
			add("Edit fields", ui.editSelectedFields)
		}
		if ui.selection.service != "" {
			add("Edit entities", ui.openEntitiesEdit)
			add("Edit values", ui.openValueObjectsEdit)
		} else {
			add("Add services", ui.openServicesEdit)
		}
	case tviewScreenProject, tviewScreenServices, tviewScreenValueObjects, tviewScreenRelationships:
		add("Edit "+strings.ToLower(ui.screenTitle()), ui.startEdit)
	}
	ui.actions.Select(0, max(0, min(selected, ui.actions.GetColumnCount()-1)))
}

func (ui *tviewUI) activateWorkspaceAction(row, column int) {
	if invoke, ok := ui.actions.GetCell(row, column).GetReference().(func()); ok {
		invoke()
	}
}

func (ui *tviewUI) renderTree() {
	ui.tree.SetSelectionChangedFunc(nil).Clear()
	selected, fallback := -1, -1
	add := func(label string, selection workspaceSelection) {
		row := ui.tree.GetRowCount()
		ui.tree.SetCell(row, 0, tview.NewTableCell(label).SetTextColor(workspacePalette.text).SetExpansion(1).SetReference(selection))
		if selection == ui.selection {
			selected = row
		}
		if selection.service == ui.selection.service && selection.entity == "" {
			fallback = row
		}
	}
	for _, service := range ui.plan.Config.Services {
		add("▾ "+service.Name, workspaceSelection{service: service.Name})
		for i, entity := range service.Entities {
			branch := "  ├ "
			if i == len(service.Entities)-1 {
				branch = "  └ "
			}
			add(branch+entity.Name, workspaceSelection{service.Name, entity.Name})
		}
	}
	if ui.tree.GetRowCount() == 0 {
		ui.tree.SetCell(0, 0, tview.NewTableCell("No services yet").SetSelectable(false))
	} else if selected < 0 {
		selected = max(0, fallback)
		if fallback < 0 && len(ui.plan.Config.Services[0].Entities) > 0 {
			selected = 1
		}
	}
	ui.selection, _ = ui.tree.GetCell(max(0, selected), 0).GetReference().(workspaceSelection)
	if row, _ := ui.tree.GetSelection(); row != selected && selected >= 0 {
		ui.tree.Select(selected, 0)
	}
	ui.tree.SetSelectionChangedFunc(func(row, _ int) {
		selection, ok := ui.tree.GetCell(row, 0).GetReference().(workspaceSelection)
		if !ok || selection == ui.selection {
			return
		}
		ui.selection = selection
		if ui.screen != tviewScreenOverview && ui.screen != tviewScreenEntities {
			ui.open(tviewScreenOverview)
			return
		}
		ui.detail.ScrollToBeginning()
		ui.renderDetail()
		ui.renderActions()
		ui.renderFooter()
	})
	ui.tree.SetSelectedFunc(func(_, _ int) { ui.open(tviewScreenOverview) })
}

func (ui *tviewUI) selectedEntityIndex(service application.ServiceSummary) int {
	for i, entity := range service.Entities {
		if entity.Name == ui.selection.entity {
			return i
		}
	}
	return -1
}

func (ui *tviewUI) editSelectedFields() {
	if service, ok := serviceSummaryByName(ui.plan.Config.Services, ui.selection.service); ok {
		if index := ui.selectedEntityIndex(service); index >= 0 {
			ui.showFieldsManager(tviewFieldsStateFromEntity(service.Name, service.Entities[index]))
		}
	}
}

func (ui *tviewUI) propertyLines() []string {
	escape := tview.Escape
	service, ok := serviceSummaryByName(ui.plan.Config.Services, ui.selection.service)
	if !ok {
		return []string{"No services yet. Open Services to add one."}
	}
	target := escape(service.Name)
	index := ui.selectedEntityIndex(service)
	if index >= 0 {
		target += " / " + escape(service.Entities[index].Name)
	}
	connection := "not configured"
	if service.HasConnectionString {
		connection = "configured"
	}
	lines := []string{"[#91e2ec::b]" + target + "[-::-]", "Connection: " + connection}
	columns := propertyRow("Name", "Type", "Class")
	columns[0] = "[#a5bdc8]" + columns[0] + "[-]"

	objects := make(map[string]bool, len(service.ValueObjects))
	for _, name := range service.ValueObjectNames {
		objects[name] = true
	}
	for _, object := range service.ValueObjects {
		objects[object.Name] = true
	}
	if index >= 0 {
		fields := service.Entities[index].Fields
		lines = append(lines, "", "[::b]Entity fields[-::-]")
		if len(fields) == 0 {
			lines = append(lines, "  No fields yet")
		} else {
			lines = append(lines, columns...)
		}
		for _, field := range fields {
			kind := "scalar"
			if objects[field.Type] {
				kind = "value object"
			}
			lines = append(lines, propertyRow(field.Name, field.Type, kind)...)
		}
	} else {
		lines = append(lines, fmt.Sprintf("Entities: %d", len(service.Entities)))
	}
	lines = append(lines, "", "[::b]Service value objects[-::-]")
	switch {
	case len(service.ValueObjects) > 0:
		lines = append(lines, columns...)
		for _, object := range service.ValueObjects {
			lines = append(lines, propertyRow(object.Name, object.Type, "reusable")...)
		}
	case len(service.ValueObjectNames) > 0:
		lines = append(lines, columns...)
		for _, name := range service.ValueObjectNames {
			lines = append(lines, propertyRow(name, "-", "reusable")...)
		}
	default:
		lines = append(lines, "  None")
	}
	return lines
}

// Wrap long model identifiers inside their own column so the type and
// classification remain readable at 80 columns without dropping information.
func propertyRow(name, typeName, class string) []string {
	const width = 17
	names := tview.WordWrap(tview.Escape(name), width)
	types := tview.WordWrap(tview.Escape(typeName), width)
	column := func(lines []string, row int) string {
		if row >= len(lines) {
			return strings.Repeat(" ", width+2)
		}
		return lines[row] + strings.Repeat(" ", max(2, width+2-tview.TaggedStringWidth(lines[row])))
	}
	rows := make([]string, max(1, len(names), len(types)))
	for row := range rows {
		rows[row] = column(names, row) + column(types, row)
		if row == 0 {
			rows[row] += class
		}
	}
	return rows
}

func (ui *tviewUI) renderWorkspaceHeader() {
	mode := "Enterprise"
	if strings.EqualFold(ui.plan.Config.GenerationMode, "simple") {
		mode = "Simple"
	}
	ui.header.SetText("[::b]microgen[-::-] / " + tview.Escape(emptyDash(ui.plan.Config.SolutionName)))
	ui.mode.SetText("Mode: " + mode)
}

func (ui *tviewUI) workspaceStatus() string {
	state := "Plan current"
	switch {
	case ui.generating:
		state = "Generating"
	case ui.planStale:
		state = "Plan stale"
	case (ui.plan.ForceRequired || ui.plan.Readiness.OutputForceRequired) && !ui.request.Force:
		state = "--force required"
	case ui.err != nil:
		state = "Action failed"
	}
	editor := "No draft"
	if ui.editOpen {
		editor = "Editor open"
	}
	status := " " + editor + "  │  " + state
	if ui.message != "" {
		status += "  │  " + tview.Escape(ui.message)
	}
	return status
}
