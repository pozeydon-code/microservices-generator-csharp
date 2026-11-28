# microgen

`microgen` generates deterministic .NET CRUD microservice scaffolds from a strict JSON config. It is CLI-first, includes a simple terminal UI for guided edits, and writes Clean Architecture-style C# projects with ASP.NET Core, EF Core SQL Server, JWT Bearer auth, health checks, and test projects.

## Quick Start

Prerequisites: Go 1.22+ and a .NET SDK supported by your config (`net8.0`, `net9.0`, or `net10.0`).

```bash
git clone <repo-url>
cd generator-microservices-go
go test ./...
go run ./cmd/microgen generate --config examples/product-service.json --output ./out
dotnet build ./out/CommercePlatform.sln -warnaserror
```

Run a generated WebApi by supplying normal .NET configuration values:

```bash
ConnectionStrings__DefaultConnection='Server=localhost;Database=Products;TrustServerCertificate=True' \
Authentication__Authority='https://issuer.example.com' \
Authentication__Audience='ProductService' \
  dotnet run --project ./out/src/ProductService/ProductService.WebApi/ProductService.WebApi.csproj
```

Use trusted certificates outside local development.

## Commands

```bash
microgen version
microgen generate --config <path> --output <dir> [--force]
microgen tui --config <path> --output <dir> [--force]
microgen tui --new --config <path> --output <dir> [--force]
```

| Command | Use |
| --- | --- |
| `version` | Print release version, source commit, and build date. |
| `generate` | Generate from an existing JSON config. |
| `tui` | Open the terminal UI over the same generation core. |
| `tui --new` | Create a starter config, then open the terminal UI. |

Useful flags:

- `--config`: strict JSON config path.
- `--output`: directory to create or replace with generated files.
- `--force`: apply selective updates to existing `microgen` output. An unchanged generation needs no flag.
- `--new`: create a starter config; refuses to overwrite an existing file.

## Terminal UI

The TUI edits the same config and uses the same generation engine as the CLI. Pick a service or entity in the **Solution tree** to inspect its saved properties and see its edit actions. The field table shows **Name**, **Type**, and **Class** (scalar or value object); reusable value objects are listed separately. Connection settings show presence only. Use the top tabs to change views. **Values** opens Value Objects and **Relations** opens Relationships. **Preview** has scrollable plan details and a separate file list; **Generate** runs generation and **Result** shows the outcome and any cleanup instructions.

Use Tab or Shift+Tab to move focus, Left/Right on tabs and action rows, Up/Down or `j`/`k` in the tree and scrollable panes, Enter to activate, and `q` or Ctrl+C to quit. Click a tab to switch views. Click an edit action or button to focus it, then double-click or press Enter to activate it. Scroll over the pane or form you want to move through. From **Overview**, `e` opens the editor for the current selection; `f` opens the selected entity's fields from **Overview** or **Entities**. On the other editable views, `e` opens that view's editor; **Entities**, **Value Objects**, and **Relationships** start with the service selected in the tree. Use `r` to refresh and `g` to open **Generate** (press it again to run, subject to plan and output checks).

In a child editor (including validation Rules), **Apply** or Ctrl+S updates the parent draft without writing the config. Esc or **Cancel** discards the child changes and returns to the parent. Use **Save** or Ctrl+S in the active manager to persist its draft. The dashboard shows the saved model; it does not stage or persist a separate global draft.

In **Project → Generation mode**, choose `simple` for compact CRUD or `enterprise` for the layered scaffold. In **Entities**, use **Fields** on a saved entity to add primitive properties such as `string`, `int`, or `Guid`. Use **Value Objects** for reusable validated types. **Delete** is a separate action.

In **Services**, open a row’s **Connection** cell to replace its connection string. The editor masks text and does not display the stored value. Apply an empty field to clear it, or press Esc to leave it unchanged; then use the parent **Save** to persist. `microgen.json` and generated `appsettings*.json` still support plaintext connection strings and are not secret stores. For real credentials, use the runtime `ConnectionStrings__DefaultConnection` environment variable instead.

## Generated Architecture

For each service, `microgen` emits Domain, Application, Infrastructure, WebApi, and architecture-test projects.

```mermaid
flowchart LR
  Domain["{Service}.Domain<br/>Primitives<br/>ValueObjects<br/>Entities"]
  Application["{Service}.Application<br/>Features<br/>DTOs<br/>Repository ports<br/>Validation"]
  Infrastructure["{Service}.Infrastructure<br/>EF configs<br/>Repositories<br/>UnitOfWork<br/>Readiness"]
  WebApi["{Service}.WebApi<br/>Controllers<br/>Auth<br/>Health<br/>Composition root"]
  Tests["{Service}.Architecture.Tests<br/>Boundary checks"]

  Application --> Domain
  Infrastructure --> Application
  Infrastructure --> Domain
  WebApi --> Application
  WebApi --> Infrastructure
  Tests -. verifies .-> Domain
  Tests -. verifies .-> Application
  Tests -. verifies .-> Infrastructure
  Tests -. verifies .-> WebApi
```

CRUD operations are generated as Application feature slices. Infrastructure owns EF Core SQL Server details, including rowversion concurrency mapping. WebApi is the executable composition root and wires controllers, auth, health checks, ProblemDetails, OpenTelemetry, Infrastructure, and startup guards.

## Generation Modes

`microgen` supports two generation modes controlled by the `mode` field in your config:

### Enterprise Mode (default)
Full Clean Architecture with CQRS, MediatR, and EntitySnapshot pattern. Recommended for production systems requiring audit trails and complex business logic.

```json
{
  "generation": {
    "mode": "enterprise"
  }
}
```

### Simple Mode
Direct handlers without CQRS, no MediatR, and no EntitySnapshot. Ideal for prototypes, internal tools, or services with straightforward CRUD operations.

```json
{
  "generation": {
    "mode": "simple"
  }
}
```

**Differences:**

| Aspect | Enterprise | Simple |
|--------|------------|--------|
| Handlers | CQRS with MediatR | Direct service methods |
| DTOs | EntitySnapshot wrapper | Plain DTOs |
| Repository | Complex with diagnostics | Simplified |
| Code volume | ~70 files per service | ~60 files per service |

## Minimal Config

```json
{
  "schemaVersion": 1,
  "generation": {
    "targetFramework": "net8.0",
    "enableValueObjectPreflight": false
  },
  "solution": {
    "name": "CommercePlatform"
  },
  "services": [
    {
      "name": "ProductService",
      "valueObjects": [
        {
          "name": "ProductName",
          "type": "string",
          "validations": {
            "required": true,
            "minLength": 3,
            "maxLength": 100,
            "validExample": "Product Prime",
            "invalidExample": "***"
          }
        }
      ],
      "entities": [
        {
          "name": "Product",
          "fields": [
            { "name": "Id", "type": "Guid" },
            { "name": "Name", "type": "ProductName" },
            { "name": "Price", "type": "decimal" }
          ]
        }
      ]
    }
  ]
}
```

Each entity needs exactly one `Id` field of type `Guid`. Supported scalar field types are `bool`, `DateTime`, `decimal`, `double`, `Guid`, `int`, `long`, and `string`. Value Objects can wrap supported scalar types and provide basic validation rules.

## Safety Guarantees

- Generation does not run `dotnet`, NuGet, shell commands, migrations, package installation, or database commands.
- Config validation rejects unknown fields, duplicate names, invalid identifiers, invalid paths, unsupported target frameworks, and invalid entity identity fields before output is created.
- Output is published through a private staging directory with deterministic ordering and formatting.
- Regeneration uses `.microgen/manifest.json` to compare the prior and new generated content. Files with unchanged generated content are left alone, including manually edited files. Untracked files are preserved.
- If a file needs to change or be deleted but has manual edits, or a new generated path collides with an untracked file, generation reports a conflict before publishing. `--force` authorizes changes only to verified generated files; it never bypasses these checks.
- Generated CRUD routes require JWT Bearer authorization; no production signing secret is generated.
- Generated dependency versions are centralized in `Directory.Packages.props` and controlled by `internal/generator/policy/dependency-policy.json`.

`microgen` protects normal local generation from accidental overwrites and misleading symlink paths. It is not a security sandbox against a malicious same-user process mutating the filesystem concurrently; generate into a trusted parent directory.

## Generated Output Notes

- Auth: WebApi reads `Authentication:Authority` and `Authentication:Audience`, including environment variables such as `Authentication__Authority` and `Authentication__Audience`.
- Health: `/health/live` stays lightweight. `/health/ready` checks SQL connectivity and generated EF model smoke queries; external failure responses stay generic.
- EF and SQL: Infrastructure uses EF Core SQL Server, bounded retries/timeouts, repositories, UnitOfWork, and shadow rowversion concurrency.
- Migrations: generated Infrastructure includes EF design-time support. For local development, run:

  ```bash
  dotnet ef migrations add InitialCreate --project ./out/src/ProductService/ProductService.Infrastructure --startup-project ./out/src/ProductService/ProductService.Infrastructure
  dotnet ef database update --project ./out/src/ProductService/ProductService.Infrastructure --startup-project ./out/src/ProductService/ProductService.Infrastructure
  ```

  Production or shared deployments should use your team's reviewed migration process.
- OpenTelemetry: generated WebApi emits vendor-neutral traces and metrics. Configure an OTLP collector with `OTEL_EXPORTER_OTLP_ENDPOINT` or explicitly disable the SDK when telemetry is not used.

## Releases

Release builds publish platform archives, checksums, SPDX SBOMs, and GitHub artifact attestations from version tags. See [`RELEASE.md`](RELEASE.md) for release validation, artifact names, package metadata handoff, and repository requirements.

### v0.4.1 hardening scope

v0.4.1 is a defensive hardening release. It refreshes release guidance, adds compile validation for the existing relationship fixture, and clarifies TUI generation status without expanding generated-project semantics.

- It does not add one-to-one relationship support.
- It does not add many-to-many relationship support.
- It does not add cross-service relationship support.

## Current Limitations

- JSON is the only input format.
- Relationships remain scoped to existing single-service one-to-many/many-to-one navigation support.
- Nested or composed Value Objects are not supported yet.
- Docker files and vendor-specific telemetry exporters are not generated.
- Request idempotency keys or operation IDs are not generated; add them at the API/application edge when mutation retries must be unambiguous.
- Production database migration rollout, backup, review, and rollback/fix-forward policy remains a team process, not generated code.
