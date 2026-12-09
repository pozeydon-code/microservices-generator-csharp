# Microgen terminal design

## Current workspace

Microgen uses a TView terminal workspace to model a solution and review the files it will generate. The shipped layout uses a persistent **Solution tree**, a scrolling **Properties** pane, and compact view tabs. It follows the selected [tree + properties artboard](design/tui-workspace/01-workspace.html). The other [artboards](design/tui-workspace/design.json) are historical alternatives, not running implementations.

![Microgen workspace with the Product entity selected and its fields and value objects visible](docs/assets/microgen-tui.png)

The tree identifies the active service or entity. The properties pane shows Name, Type, and Class for entity fields, and lists reusable value objects separately. The workspace shows the current generation mode and whether a connection is configured, never its stored value. **Preview** shows planned files; **Result** shows what generation did. See the [terminal UI guide](docs/terminal-ui.md) for the current controls and a live Preview capture.

### Interaction constraints

- Make 80×24 usable with keyboard and mouse; at larger sizes, spend the extra space on context. Use one monospace grid, a single accent, and a labeled warning role. Focus, selection, and unsaved changes must not rely on color alone.
- Keep context close to the active item. The action row opens the real managers; no prototype-only controls or global Save.
- Keep the child form, parent draft, saved JSON, and generation plan distinct. Child Apply updates the parent draft; parent Save writes it. Cancel discards the child changes, a save failure should retain the draft, and a stale plan must not appear ready.

## Proposed TUI-first launcher

**Status: proposed; not implemented.** The current workspace still opens with `microgen tui --config <path> --output <dir>`.

The proposal makes `microgen` alone the interactive entry point. Let the user **Open a project** or **Create a project**, choose the config and output location, then enter the same workspace. Preview and Generate remain explicit actions; opening the launcher does not modify the filesystem. An existing config must not be overwritten when creating a project.

Keep explicit CLI commands and flags for automation and direct access. A non-interactive invocation should not start a TUI. Before implementation, settle how config and output paths are selected, the non-interactive usage and exit contract, and how cancellation returns control without leaving a partial project.
