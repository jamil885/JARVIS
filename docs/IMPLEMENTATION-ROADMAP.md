# JARVIS — hoja de implementación

**Base arquitectónica:** ADR-0001 (Go core).  
**Documentos de producto:** JARVIS-SRS v1.0, SAD v1.0/v1.1, SEC v1.0, DATA v1.0 y API v1.0.  
**Regla de estado:** un requisito solo se marca como completado cuando existe evidencia reproducible; un diseño o archivo fuente no equivale a una prueba ejecutada.

## Decisiones vinculantes

| Área | Decisión |
|---|---|
| Core/backend | Go: API, orquestación, tool registry, políticas y comunicación con nodos |
| IA especializada | Python opcional, detrás de contratos/adaptadores |
| Código nativo/performance | C++ solo con necesidad y medición |
| Datos | PostgreSQL fuente de verdad; pgvector como índice derivado |
| Cliente | React + TypeScript |
| Arquitectura | Monolito modular; no microservicios prematuros |
| Despliegue | Local primero; híbrido solo con clasificación, autorización y controles de residencia |
| API | REST JSON bajo `/api/v1`; OpenAPI como contrato |
| Seguridad | Deny-by-default; el LLM nunca concede permisos |

## Estado observado al iniciar esta rama

- PR #3 aporta servidor HTTP Go mínimo, endpoints de salud, request ID, errores JSON y CI Go.
- FastAPI continúa en el repositorio como implementación de referencia temporal.
- No hay todavía persistencia funcional de sesiones/mensajes en Go, identidad local, autorización persistente ni proveedor de modelo integrado.
- El esquema inicial SQL se incorpora en esta rama; aún requiere runner, aplicación contra PostgreSQL y pruebas de integración.
- No declarar Sprint 0 ni Sprint 1 terminados hasta satisfacer las puertas de calidad de abajo.

## Sprint 0 — Fundaciones

| Entregable | Criterio verificable | Estado al crear esta guía |
|---|---|---|
| ADR Go core | Decisión registrada y reflejada en README | Hecho |
| Servidor Go mínimo | `go test ./...`, health y CI | Implementado en PR #3; CI Go observado verde |
| Configuración local PostgreSQL | Compose local, secretos fuera de Git | Infraestructura Compose existente; no revalidada aquí |
| Esquema versionado | Migraciones up/down, runner Go, tracking/checksum y ciclo up/down probado contra PostgreSQL | SQL y runner implementados en PR #5/#6; CI de integración pendiente de resultado |
| CI de esquema | Aplicar desde DB vacía, validar idempotencia, versión, rollback y reaplicación | Workflow PostgreSQL 17 añadido en PR #6; ejecución pendiente de resultado |
| Contratos API | OpenAPI versionado y pruebas de contrato | Pendiente |
| Lint/tests del componente Python heredado | Ruff y pytest pasan | Pendiente; PR #3 reportó fallos Ruff SIM117 e I001 |
| Configuración reproducible | Instrucciones probadas desde entorno limpio | Pendiente de ejecución E2E |

**Salida Sprint 0:** entorno reproducible y CI verde, incluyendo Go, componente Python mantenido temporalmente, PostgreSQL, migraciones y contratos.

## Sprint 1 — Core v0.1

Orden recomendado:

1. **Identidad local:** primer propietario, credenciales derivadas con algoritmo resistente, rotación/revocación de sesiones; nunca persistir tokens en claro.
2. **Autenticación HTTP:** middleware Go, identidad en contexto, errores uniformes y límites básicos. No habilitar rutas protegidas sin auth.
3. **Repositorios PostgreSQL:** interfaces en Go; cada consulta de recursos valida ownership en SQL, no solo en la UI.
4. **Sesiones y mensajes:** creación, listado/recuperación por ID y orden estable; escrituras transaccionales.
5. **Auditoría:** eventos de seguridad/operación correlacionados por request_id/trace_id; minimizar metadatos y evitar secretos.
6. **ModelProvider mock:** interfaz estable y proveedor simulado para probar streaming, errores y recuperación sin depender de una API externa.
7. **API y contratos:** endpoints de conversación en Go, OpenAPI y pruebas de contrato; FastAPI se mantiene hasta paridad.
8. **Pruebas E2E:** crear sesión, escribir/leer 10 mensajes, reiniciar servicios y verificar orden e integridad; comprobar aislamiento entre usuarios.
9. **Retirada gradual de FastAPI:** solo tras equivalencia funcional, pruebas de autorización, contrato e integración.

### Criterios de aceptación Sprint 1

- FR-001: sesión autenticada y mensajes con identidad, tiempo y orden; prueba tras reinicio.
- FR-002/003: streaming con fragmentos ordenados, errores tipados y proveedor intercambiable.
- FR-004: conversaciones recuperables tras reinicio.
- FR-005/006: herramientas desconocidas o no autorizadas denegadas; sin efecto externo y con auditoría.
- FR-008: eventos correlacionados por request_id y trace_id.
- NFR-001: cero ejecuciones no autorizadas en la suite negativa.
- NFR-003: ningún mensaje confirmado perdido tras reinicio controlado.
- NFR-004/005/008: contratos, integración y trazabilidad en CI.

## Fuera de alcance inmediato

No iniciar todavía agentes autónomos, ejecución arbitraria de comandos, control IoT real, sincronización cloud, memoria vectorial productiva ni microservicios. Esas capacidades dependen de identidad, políticas, auditoría y persistencia seguras.

## Riesgos y decisiones pendientes

- Definir el flujo exacto de bootstrap del propietario y recuperación de cuenta antes de exponer acceso remoto.
- Fijar política de retención de auditoría y mensajes antes de producción.
- Aprobar OpenAPI y esquema de datos completos antes de ampliar Sprint 1.
- Definir RPO/RTO y probar restauración antes de mover datos fuera del equipo local.
- Mantener FastAPI solo como puente; evitar mantener dos APIs de producto en paralelo indefinidamente.
