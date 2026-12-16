# JARVIS — hoja de implementación

**Base arquitectónica:** ADR-0001 (Go core).  
**Documentos:** JARVIS-SRS, SAD, SEC, DATA y API.  
**Regla:** un requisito solo se marca completo con evidencia reproducible; el código sin prueba no equivale a aceptación.

## Decisiones vinculantes

| Área | Decisión |
|---|---|
| Core/backend | Go: API, orquestación, tool registry, políticas y nodos |
| IA especializada | Python opcional detrás de adaptadores |
| Nativo/performance | C++ solo con necesidad medida |
| Datos | PostgreSQL fuente de verdad; pgvector índice derivado |
| Cliente | React + TypeScript |
| Arquitectura | Monolito modular |
| Despliegue | Local primero; híbrido bajo clasificación y autorización |
| API | REST JSON /api/v1, OpenAPI 3.1 |
| Seguridad | Deny-by-default; el LLM nunca concede permisos |

## Estado Sprint 0 — Fundaciones

| Entregable | Evidencia / criterio | Estado |
|---|---|---|
| ADR Go core | ADR-0001 y README alineados | Completado |
| Servidor HTTP Go | Health, request ID, errores JSON, timeouts HTTP y tests | Implementado; CI Go verde |
| PostgreSQL local | Compose con publicación loopback y contraseña desde .env | Implementado; prueba en máquina del usuario pendiente |
| Esquema y runner | SQL up/down, tracking, checksum, advisory lock, transacción por migración | Implementado |
| CI de migraciones | Aplicar, repetir, rollback y reaplicar en PostgreSQL 17 | El PR pasó; ejecución post-merge falló por HTTP 429 de Docker Hub al descargar la imagen, no por tests. Re-run en curso |
| Contrato HTTP | OpenAPI 3.1 para liveness/readiness y esquema de error | Añadido en esta rama |
| Readiness real | Ping PostgreSQL con timeout; 503 si URL ausente o DB inaccesible | Añadido en esta rama; pendiente CI |
| Python heredado | Ruff y pytest | Verde en CI |
| Higiene repo | .gitignore y eliminación de Zone.Identifier | Integrado mediante PR #1 |
| Instalación reproducible | Pasos documentados; ejecución limpia en Windows 11/WSL2 | Pendiente de validar en el equipo destino |

**Puerta de salida Sprint 0:** Go CI, API CI y PostgreSQL Migrations CI verdes en el HEAD final; migraciones probadas sobre DB limpia; documentación y OpenAPI revisados; arranque local repetible. El chequeo WSL2/hardware requiere ejecución en el equipo Windows del propietario y no se puede certificar desde GitHub Actions.

## Sprint 1 — Core v0.1

El PR #2 existente no se fusiona tal como está: implementa rutas en FastAPI, introduce una segunda migración de sesiones que duplica el esquema canónico y no está alineado con la decisión de Go core. Sus ideas funcionales pueden reutilizarse, pero la implementación de producto se hará en Go sobre migrations/000001_initial_core_schema.

| Orden | Entregable | Criterio de aceptación |
|---|---|---|
| 1 | Bootstrap del propietario | Primer usuario creado de forma explícita; contraseña con KDF resistente; no hay credenciales por defecto |
| 2 | Auth middleware Go | Token opaco de alta entropía, digest almacenado, expiración/revocación y fallar cerrado |
| 3 | Repositorios PostgreSQL | Ownership aplicado en SQL para cada recurso |
| 4 | Sessions/messages | Crear, listar y recuperar; secuencia monotónica y persistencia transaccional |
| 5 | Auditoría | Actor, acción, recurso, outcome, request_id/trace_id; sin secretos ni prompts completos |
| 6 | ModelProvider | Interfaz estable y mock determinista; errores tipados y streaming ordenado |
| 7 | API/OpenAPI | Contratos de sesiones y mensajes, validación y errores consistentes |
| 8 | Pruebas E2E | 10 mensajes sobreviven reinicio; aislamiento de usuarios; token ausente/revocado denegado |
| 9 | Paridad FastAPI | Mantener Python como puente hasta contrato, autorización e integración equivalentes |

### Límites de Sprint 1

No habilitar herramientas con efectos externos, agentes autónomos, comandos arbitrarios, IoT real, cloud ni memoria vectorial productiva. La autorización del core debe estar separada del modelo y denegar por defecto.

## Riesgos y decisiones pendientes

- El bootstrap del propietario será local y explícito; no habrá endpoint público de registro abierto.
- Definir retención y borrado de mensajes/auditoría antes de producción.
- Probar backup y restore, y fijar RPO/RTO antes de mover datos fuera del equipo.
- No ejecutar migraciones automáticamente al iniciar el servidor.
- No mantener dos APIs de producto en paralelo más allá del período de paridad.
