# Generated architecture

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

## Run a generated API

First generate and build the product example from the [quick start](../README.md#quick-start). Set `ConnectionStrings__DefaultConnection`, `Authentication__Authority`, and `Authentication__Audience` to match your SQL Server and JWT issuer before running the generated project:

```bash
dotnet run --project ./out/ProductService/src/ProductService.WebApi
```

The generated app reports its listening addresses on startup. Check `/health/live` first; `/health/ready` also requires SQL connectivity and a working EF model. CRUD routes require a valid bearer token. Keep real credentials out of the JSON config and version control, and use trusted certificates outside local development.

## Generated Output Notes

- Auth: WebApi reads `Authentication:Authority` and `Authentication:Audience`, including environment variables such as `Authentication__Authority` and `Authentication__Audience`.
- Health: `/health/live` stays lightweight. `/health/ready` checks SQL connectivity and generated EF model smoke queries; external failure responses stay generic.
- EF and SQL: Infrastructure uses EF Core SQL Server, bounded retries/timeouts, repositories, UnitOfWork, and shadow rowversion concurrency.
- Migrations: generated Infrastructure includes EF design-time support. For local development, run:

  ```bash
  dotnet ef migrations add InitialCreate --project ./out/ProductService/src/ProductService.Infrastructure --startup-project ./out/ProductService/src/ProductService.Infrastructure
  dotnet ef database update --project ./out/ProductService/src/ProductService.Infrastructure --startup-project ./out/ProductService/src/ProductService.Infrastructure
  ```

  Production or shared deployments should use your team's reviewed migration process.
- OpenTelemetry: generated WebApi emits vendor-neutral traces and metrics. Configure an OTLP collector with `OTEL_EXPORTER_OTLP_ENDPOINT` or explicitly disable the SDK when telemetry is not used.

[Back to the README](../README.md)
