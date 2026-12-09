# Terminal UI

Run `microgen` with no arguments to open the launcher. It requires both stdin and stdout to be terminals; if either is redirected, the command prints usage to stderr and exits with status 2.

![Microgen startup showing Open project, the config and output paths, and Open workspace and Cancel buttons](assets/microgen-launcher.png)

*Captured from the real launcher in an 80×24 terminal.*

- Choose **Open project** to load an existing JSON config, or **Create project** to start a new one.
- Edit **Config file** and **Output directory**. Relative paths are resolved from the current directory. To create a config, its parent directory must already exist.
- Select **Open workspace** or **Create and open**. If validation fails, correct the paths without leaving the launcher. **Cancel** or Esc exits without writing anything.
- Only **Create and open** writes a starter config, and it refuses to replace an existing path. Neither action writes generated output; use **Generate** in the workspace for that.

The workspace edits the same JSON used by `microgen generate`. To skip the launcher and open a known config directly:

```bash
microgen tui --config examples/product-service.json --output ./out
```

## Inspect and edit

Pick a service or entity in the **Solution tree** to inspect its saved properties and see its edit actions. The field table shows **Name**, **Type**, and **Class** (scalar or value object); reusable value objects are listed separately. Connection settings show presence only. Use the top tabs to change views. **Values** opens Value Objects and **Relations** opens Relationships. **Preview** has scrollable plan details and a separate file list; **Generate** runs generation and **Result** shows the outcome and any cleanup instructions.

## Keyboard and mouse

| Action | Input |
| --- | --- |
| Move focus | Tab / Shift+Tab |
| Navigate tabs and action rows | Left / Right, or click a tab |
| Navigate the tree or a scrollable pane | Up / Down, `j` / `k`, or scroll over the pane |
| Activate an action | Enter or double-click; a single click focuses an action |
| Edit the selection or current view | `e` |
| Edit the selected entity's fields | `f` in **Overview** or **Entities** |
| Refresh the plan | `r` |
| Open **Generate** | `g`; press again to run, subject to plan and output checks |
| Quit | `q` or Ctrl+C |

The **Entities**, **Value Objects**, and **Relationships** editors start with the service selected in the tree.

## Preview before generating

Open **Preview** to see the output directory, generation action, and planned files. If the plan matches what you expect, use **Generate** to write output and **Result** to check what happened.

![microgen Preview showing an output directory and a scrollable list of files planned for creation](assets/microgen-preview.png)

*Captured from a running `microgen tui` session in a 112×30 terminal, using the [catalog example](../examples/catalog-service.json). Preview did not create the output directory.*

## Apply versus save

In a child editor (including validation Rules), **Apply** or Ctrl+S updates the parent draft without writing the config. Esc or **Cancel** discards the child changes and returns to the parent. Use **Save** or Ctrl+S in the active manager to persist its draft. The dashboard shows the saved model; it does not stage or persist a separate global draft.

In **Project → Generation mode**, keep `enterprise` to match the quickstart. See [generation modes](../README.md#generation-modes) to compare `enterprise` and `simple`. In **Entities**, use **Fields** on a saved entity to add primitive properties such as `string`, `int`, or `Guid`. Use **Value Objects** for reusable validated types. **Delete** is a separate action.

In **Services**, open a row’s **Connection** cell to replace its connection string. The editor masks text and does not display the stored value. Apply an empty field to clear it, or press Esc to leave it unchanged; then use the parent **Save** to persist. `microgen.json` and generated `appsettings*.json` still support plaintext connection strings and are not secret stores. For real credentials, use the runtime `ConnectionStrings__DefaultConnection` environment variable instead.

[Back to the README](../README.md)
