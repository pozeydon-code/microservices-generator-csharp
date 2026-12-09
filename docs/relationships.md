# Entity relationships

Declare relationships in `services[].relationships`. Both entities must be distinct and belong to that same service. The runnable examples below use the default `enterprise` mode.

> The current `simple` output can fail to compile with `CS0246` for generated application types, even without relationships. Use `enterprise` for the examples below.

| Relationship | How to model it |
| --- | --- |
| One-to-many / many-to-one | Declare one edge using `one-to-many` or `many-to-one`. Both values generate the same mapping; do not declare the inverse separately. |
| One-to-one | Not supported. The generator does not create a unique foreign key for a one-to-one relationship. |
| Many-to-many | Not supported as a native edge. Model the association as an ordinary entity with two one-to-many edges. |
| Cross-service | Not supported. Relationship endpoints must be in the same service. |

In the [customer/order example](../examples/relationship-service.json), `Customer` is the principal (the one side) and `Order` is the dependent (the many side). `foreignKeyName` names the dependent's `CustomerId`, `required: true` makes that association mandatory, and `principalNavigation` and `dependentNavigation` name `Customer.Orders` and `Order.Customer`. `required: false` allows an order without a customer; it does not require any customer to have an order.

The [student/course example](../examples/relationship-join-service.json) models enrollment as `StudentCourse`, with its own `Guid Id`, a `StudentId`, and a `CourseId`. The generated mappings link each student and course to its enrollments. There are no direct student-to-course navigation properties, and the generator does not enforce uniqueness of the `(StudentId, CourseId)` pair.

Generate and build both examples from the repository root using a .NET SDK that can build .NET 8 projects:

```bash
out=$(mktemp -d)
go run ./cmd/microgen generate --config examples/relationship-service.json --output "$out/orders"
dotnet build "$out/orders/RelationshipService/RelationshipService.sln" --nologo -warnaserror

go run ./cmd/microgen generate --config examples/relationship-join-service.json --output "$out/enrollment"
dotnet build "$out/enrollment/EnrollmentService/EnrollmentService.sln" --nologo -warnaserror
```

[Back to the README](../README.md)
