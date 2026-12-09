# Roadmap de microgen

## Estado actual

| Hito | Estado |
| --- | --- |
| [`v0.9.1`](https://github.com/pozeydon-code/microservices-generator-csharp/releases/tag/v0.9.1) | Publicado. Workspace TUI con árbol y propiedades, edición por teclado y mouse, preview, y mejoras de seguridad y estabilidad. |
| `v0.10.0` | En preparación, sin tag. Ya están en `main` la renovación del README, las guías y capturas, los ejemplos de relaciones y el arreglo de compilación del modo `simple`. |

Los cambios incluidos en `v0.10.0` se registran en el [changelog](CHANGELOG.md). La [guía de relaciones](docs/relationships.md) distingue lo soportado hoy de los patrones alternativos: uno a muchos dentro del mismo servicio y entidad intermedia explícita, sin relaciones nativas uno a uno ni muchos a muchos.

## Próximo cambio propuesto: entrada principal por TUI

Que `microgen` sin argumentos abra, en una terminal interactiva, una pantalla para crear o abrir un proyecto y elegir su directorio de salida. Desde ahí se entra al workspace existente para editar, previsualizar y generar.

- Conservar `microgen generate` y `microgen tui --config … --output …` para scripts, CI y acceso directo.
- No iniciar una UI si la entrada o la salida no son interactivas. Definir el mensaje de ayuda y el código de salida antes de implementar.
- No escribir archivos ni reemplazar una configuración existente por el solo hecho de abrir el selector. Mantener los mismos controles de guardado y generación.

Este flujo figura en [DESIGN.md](DESIGN.md#proposed-tui-first-launcher). No está implementado ni comprometido para `v0.10.0`.

## Hitos posteriores

### v0.11.0 — Validación del código generado

El CI ya genera, compila y prueba fixtures con .NET 8. Pendiente: hacer explícita la matriz de frameworks, modos y funcionalidades, con pruebas de compilación y de ejecución donde correspondan.

### v0.12.0 — Gateway con JWT

El gateway ya tiene routing con YARP. Pendiente: validación JWT y health checks propios del gateway, con pruebas de integración que cubran el acceso y el routing a los servicios downstream.

### v1.0.0 — Release estable

Validar instalación, actualización, escenarios de producción y documentación antes de declarar la versión estable.

## Deudas técnicas separadas

- El modo `simple` ya genera soluciones compilables en los casos cubiertos. El transporte del token de concurrencia para clientes de `update` y `delete` queda pendiente por separado: las respuestas actuales no exponen ese token.
- Validar las pruebas SQL del scaffold en el entorno de CI o con una instancia de prueba, sin inferir su resultado de las pruebas unitarias y WebApi sin SQL.
