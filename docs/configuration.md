# Configuration example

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
            "pattern": "^[A-Za-z0-9 .'-]+$",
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

See [entity relationships](relationships.md) for references between entities in the same service.

[Back to the README](../README.md)
