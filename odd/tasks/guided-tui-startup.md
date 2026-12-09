# Guided TUI startup
Branch: `feat/guided-tui-startup`. Base: `v0.10.0` (`6ccbfbe`).
Scope: interactive entry into the existing workspace; preserve explicit commands and non-interactive fallback. No push or release.

## Specs
S1. User: "quisiera que sea mejor directamente un tui como principal para todo" and "vale entonces ahora si continuemos con el arranque guiado". Follow the accepted proposal: "`microgen` sin argumentos abra la TUI: crear o abrir un proyecto, elegir la carpeta de salida, editar, previsualizar y generar. Los comandos actuales seguirían funcionando para automatización y CI." The existing workspace owns subsequent edit/preview/generate actions.
S2. User selected "Campos de ruta editables (recomendado)" after "El flujo inicial sería `microgen` → Abrir o crear proyecto → elegir configuración y salida → entrar al workspace." Keep paths editable; no file-browser scope.

## Tasks
T1 [S1–S2] Route: parent, design handoff. Complete: baseline no-argument terminal captures and structural/script validation of three launcher artboards. Commit: pending.
T2 [S1–S2] Route: implement and verify. Complete: native launcher, filesystem safety, CLI compatibility, PTY captures at 80×24/140×40/180×50, and conditional skip for .NET 10 SDK. Commit: pending.
T3 [S1–S2] Route: parent and independent verifier. Run complete checks, terminal captures and work-unit review. Commit: pending.

## Log
L1. User: "vale entonces ahora si continuemos con el arranque guiado"
L2. Launcher intent: "ademas crees que sea necesario tener que siempre correr por comando todo? tipo microgen tui --config examples/product-service.json --output ./out .... quisiera que sea mejor directamente un tui como principal para todo".
L3. User selected "Campos de ruta editables (recomendado)". No-argument invocation currently prints usage to stderr and exits 2. Preserve it when either stdin or stdout is not a terminal. Keep existing release-bookkeeping edits in PLAN.md and CHANGELOG.md out of launcher changes.
L4. Terminal baseline captured at 180×50, 140×40 and 80×24 in `/tmp/gpI5o3rs/tmp.GQanegSvtE`; 80×24 image inspected. Current no-argument usage wraps and provides no interactive entry. `design/tui-launcher/01-inline-paths.html` chosen; `02-choose-then-paths.html` and `03-split-context.html` are alternatives. The chosen layout keeps action, config path, output path, errors and confirmation visible in one screen; reuse the existing themes, no filesystem browser. Browser auto-open unavailable; canvas URL returned for manual access.
L5. PTY verification: Open/cancel at all three sizes leaves config and output unchanged. Create writes a starter only after explicit confirmation, then enters the workspace; no generated output is written. CLI compatibility: nine redirect/command scenarios produce identical stdout/stderr/exit between the candidate and the v0.10.0 baseline.
L6. Full Go suite passes with SDK 10 + runtime 8 combined `DOTNET_ROOT`; `TestGeneratedSimpleSolutionsBuild` skips on .NET 10 SDK (known CLR abort 0x80131506 on this WSL; CI uses .NET 8 SDK container). Risk item 3: shared CLI dispatch and starter publication; independent verifier failed by quota, no evidence returned.
