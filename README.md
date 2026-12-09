<div align="center">

# microgen

**From a JSON model to a buildable .NET CRUD service.**

Generate a Clean Architecture scaffold from the CLI or edit the same model in an interactive terminal workspace.

[![Release](https://img.shields.io/github/v/release/pozeydon-code/microservices-generator-csharp)](https://github.com/pozeydon-code/microservices-generator-csharp/releases) [![Go CI](https://github.com/pozeydon-code/microservices-generator-csharp/actions/workflows/go.yml/badge.svg?branch=main)](https://github.com/pozeydon-code/microservices-generator-csharp/actions/workflows/go.yml) [![License](https://img.shields.io/github/license/pozeydon-code/microservices-generator-csharp)](LICENSE)

[Quick start](#quick-start) · [Terminal UI](#terminal-ui) · [Documentation](#documentation) · [Releases](https://github.com/pozeydon-code/microservices-generator-csharp/releases)

</div>

![The microgen terminal workspace with Product selected in the solution tree, its fields and value objects shown in the properties pane](docs/assets/microgen-tui.png)

*The terminal workspace running the [catalog example](examples/catalog-service.json). See the [generation preview](docs/terminal-ui.md#preview-before-generating) before writing files.*

## What you get

| Start with | Get |
| --- | --- |
| Services, entities, fields, and value objects in JSON | Repeatable C# scaffolds with ASP.NET Core, application and domain projects, and architecture tests. |
| Relationships between entities in one service | EF Core SQL Server mappings, foreign keys, and navigation properties for [supported relationships](docs/relationships.md). |
| An existing generated workspace | A preview of proposed changes and selective regeneration that refuses to overwrite conflicting manual edits. |

## Quick start

**1. Download:** Get the archive for your OS and architecture from the [latest release](https://github.com/pozeydon-code/microservices-generator-csharp/releases/latest). Linux and macOS use `.tar.gz`; Windows uses `.zip`. Check the archive against `checksums.txt`, extract it, and add the directory containing `microgen` (`microgen.exe` on Windows) to `PATH`. Go is not required for the release binary. See [release verification](RELEASE.md#github-actions-publication-order) for attestations and SBOMs.

**2. Launch the guided TUI:**

```bash
microgen
```

This opens the launcher when both stdin and stdout are terminals. Choose **Open project** or **Create project**, set the config and output paths, then enter the workspace to edit, preview, and generate.

**3. Build the generated output:**

After generating, build the C# solution with a .NET SDK that can build .NET 8 projects:

```bash
dotnet build ./out/ProductService/ProductService.sln --nologo -warnaserror
```

Generation itself does not run `dotnet`, connect to a database, or install dependencies. To run the API with SQL Server and a JWT issuer, follow [Run a generated API](docs/generated-architecture.md#run-a-generated-api).

**Build from source.** Requires Go 1.22+ and a .NET SDK. Clone the repository and run:

```bash
git clone https://github.com/pozeydon-code/microservices-generator-csharp.git
cd microservices-generator-csharp
go run ./cmd/microgen generate --config examples/product-service.json --output ./out
dotnet build ./out/ProductService/ProductService.sln --nologo -warnaserror
```

Replace `go run ./cmd/microgen` with `microgen` if you have the binary.

## Terminal UI

Run `microgen` with no arguments in an interactive terminal. Choose **Open project** or **Create project**, then edit the config and output paths. The workspace lets you inspect the solution tree, edit entities and fields, and preview the plan before generating output.

To open a known config directly, run `microgen tui --config examples/product-service.json --output ./out`.

Child **Apply** updates the parent draft; parent **Save** writes the config. See the [terminal UI guide](docs/terminal-ui.md) for keyboard, mouse, and connection settings. Use a separate config when trying edits you do not want to keep.

## Commands

| Command | Use |
| --- | --- |
| `microgen` | Open the guided launcher when both stdin and stdout are terminals; otherwise print usage to stderr and exit 2. |
| `microgen --help` | Show usage. |
| `microgen version` | Print the release version, source commit, and build date. |
| `microgen generate --config <path> --output <dir> [--force]` | Generate C# from an existing JSON file. |
| `microgen tui --config <path> --output <dir> [--force]` | Open an existing config in the terminal workspace. |
| `microgen tui --new --config <path> --output <dir> [--force]` | Create a starter config and open it in the terminal. It refuses to overwrite an existing config. |

## Safe regeneration

- The generator validates strict JSON before writing output. It publishes generated files through staging rather than writing over the target file by file.
- A manifest at `.microgen/manifest.json` tracks generated files. A no-op regeneration does not need `--force` and preserves manual and untracked files.
- `--force` authorizes updates to verified generated output; it does not authorize arbitrary directory replacement. If a changed or removed generated file has manual edits, or a new path collides with an untracked file, generation reports the conflict without overwriting it.
- Use a trusted output parent directory. Generation is not a security sandbox. Config files and generated `appsettings*.json` are not secret stores.

## Generation modes

Use the default **`enterprise`** mode for the quick start and relationship examples. It generates CQRS feature slices with MediatR.

**`simple`** generates direct CRUD services instead of MediatR handlers. The generator's .NET build regression covers the relationship example, the same example without relationships, and the simple Value Object example.

## Configuration example

A string value object can declare examples that must agree with its validation rules. For instance, a product name constrained to 3–100 characters using letters, numbers, spaces, periods, apostrophes, or hyphens can use:

```json
{
  "validExample": "Product Prime",
  "invalidExample": "***"
}
```

See the complete [JSON configuration](docs/configuration.md) for where to declare a value object and reference it from a field.

## Documentation

| I want to… | Go to |
| --- | --- |
| Write my first JSON model | [Configuration example](docs/configuration.md) |
| Edit the model and preview output interactively | [Terminal UI guide](docs/terminal-ui.md) |
| Model an association between entities | [Entity relationships](docs/relationships.md) |
| Understand the generated layers or run the API | [Generated architecture](docs/generated-architecture.md) |
| Verify a release or prepare packaging metadata | [Release contract](RELEASE.md) |
| See what changed or what's planned | [Changelog](CHANGELOG.md) · [Roadmap](PLAN.md) |

## Current limitations

- JSON is the only input format. Nested or composed value objects are not supported.
- Relationship edges are scoped to one service. There is no one-to-one edge and no many-to-many edge. See the [support table](docs/relationships.md) for the explicit junction-entity pattern.
- Docker files, vendor-specific telemetry exporters, and request idempotency keys are not generated.
- Deployment, credential management, and production database migration review remain your responsibility.

For historical context, [v0.4.1 was a hardening release](RELEASE.md#v041-hardening-validation): it did not expand the supported relationship types.
