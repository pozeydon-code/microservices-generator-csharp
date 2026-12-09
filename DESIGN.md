# Microgen terminal design

## Current workspace

Microgen uses a TView terminal workspace to model a solution and review the files it will generate. The shipped layout uses a persistent **Solution tree**, a scrolling **Properties** pane, and compact view tabs. It follows the selected [tree + properties artboard](design/tui-workspace/01-workspace.html). The other [artboards](design/tui-workspace/design.json) are historical alternatives, not running implementations.

![Microgen workspace with the Product entity selected and its fields and value objects visible](docs/assets/microgen-tui.png)

The tree identifies the active service or entity. The properties pane shows Name, Type, and Class for entity fields, and lists reusable value objects separately. The workspace shows the current generation mode and whether a connection is configured, never its stored value. **Preview** shows planned files; **Result** shows what generation did. See the [terminal UI guide](docs/terminal-ui.md) for the current controls and a live Preview capture.

### Interaction constraints

- Make 80×24 usable with keyboard and mouse; at larger sizes, spend the extra space on context. Use one monospace grid, a single accent, and a labeled warning role. Focus, selection, and unsaved changes must not rely on color alone.
- Keep context close to the active item. The action row opens the real managers; no prototype-only controls or global Save.
- Keep the child form, parent draft, saved JSON, and generation plan distinct. Child Apply updates the parent draft; parent Save writes it. Cancel discards the child changes, a save failure should retain the draft, and a stale plan must not appear ready.

## TUI-first launcher

**Status: Implemented in v0.10.1.** `microgen` sin argumentos abre el launcher interactivo. Permite **Open a project** o **Create a project**, elegir la ubicación del config y output, y entrar al workspace. Preview y Generate permanecen como acciones explícitas; abrir el launcher no modifica el filesystem. Crear un proyecto rechaza sobrescribir configs existentes.

Comandos CLI explícitos y flags para automatización y acceso directo permanecen disponibles. La invocación no interactiva no inicia TUI (imprime usage en stderr y sale con código 2).
