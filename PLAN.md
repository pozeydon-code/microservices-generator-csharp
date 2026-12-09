# Roadmap de microgen

## Estado actual

| Hito | Estado |
| --- | --- |
| [`v0.10.1`](https://github.com/pozeydon-code/microservices-generator-csharp/releases/tag/v0.10.1) | Publicado. Guided TUI launcher: `microgen` sin argumentos abre un launcher interactivo para crear o abrir proyectos, con paths editables y confirmación explícita. |
| [`v0.10.0`](https://github.com/pozeydon-code/microservices-generator-csharp/releases/tag/v0.10.0) | Publicado. Renovación del README, guías ilustradas, ejemplos de relaciones y arreglo de compilación del modo `simple`. |
| [`v0.9.1`](https://github.com/pozeydon-code/microservices-generator-csharp/releases/tag/v0.9.1) | Publicado. Workspace TUI con árbol y propiedades, edición por teclado y mouse, preview, y mejoras de seguridad y estabilidad. |

Los cambios incluidos en `v0.10.0` se registran en el [changelog](CHANGELOG.md). La [guía de relaciones](docs/relationships.md) distingue lo soportado hoy de los patrones alternativos: uno a muchos dentro del mismo servicio y entidad intermedia explícita, sin relaciones nativas uno a uno ni muchos a muchos.

## Entrada principal por TUI

**Implementado en v0.10.1.** `microgen` sin argumentos y con terminal interactiva abre un launcher guiado con acciones **Open project** y **Create project**, paths editables, y confirmación explícita antes de escribir. Crear escribe un starter config atómicamente (hard link) solo tras confirmación explícita y rechaza reemplazar paths existentes o symlinks dangling. Cancelar y fallos de validación no escriben nada.

Comandos CLI explícitos, `--help`, y uso no interactivo permanecen sin cambios. El workspace TUI existente (`microgen tui --config … --output …`) sigue disponible para edición, preview y generación.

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
