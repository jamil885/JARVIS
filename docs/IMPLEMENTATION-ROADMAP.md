# JARVIS — hoja de implementación

**Base:** ADR-0001 (Go core). **Requisitos:** JARVIS-SRS, SAD, SEC, DATA y API.  
**Regla:** solo se marca completo con evidencia reproducible.

## Decisiones vinculantes
- Go es el core; Python queda como componente especializado/transitorio.
- PostgreSQL es fuente de verdad; pgvector será índice derivado.
- Monolito modular; local primero.
- REST JSON /api/v1 con OpenAPI 3.1.
- Deny-by-default; el LLM nunca concede permisos ni ejecuta acciones.

## Sprint 0 — Fundaciones

| Entregable | Estado |
|---|---|
| ADR Go, servidor HTTP, health, request ID y timeouts | Completado; CI Go verde |
| PostgreSQL local y migraciones up/down, checksum y advisory lock | Implementado; PostgreSQL Migrations CI verde |
| CI de Go, Python y migraciones | Verde en HEAD fusionado |
| Contrato OpenAPI de salud | Completado |
| Higiene repo y documentación | Completado |
| Prueba limpia en Windows 11/WSL2 del equipo destino | Pendiente; requiere ejecución local del propietario |

Sprint 0 queda cerrado en repositorio/CI. La validación de instalación real en el equipo Windows sigue siendo una comprobación externa pendiente.

## Sprint 1 — Core v0.1

| Entregable | Estado | Evidencia / pendiente |
|---|---|---|
| Bootstrap local del propietario | Implementado | CLI de un solo uso lógico; bloquea si ya existe un usuario. Probar con PostgreSQL real |
| Hash de contraseña | Implementado | Argon2id: 64 MiB, 3 iteraciones, 2 lanes |
| Login/logout | Implementado | Bearer opaco aleatorio, SHA-256 en DB, 12 h, revocación |
| Middleware de autenticación | Implementado | Fail-closed; token ausente/inválido da 401 |
| Sesiones y ownership | Implementado | SQL filtra por propietario; sesión ajena responde 404 |
| Mensajes y proveedor mock | Implementado | User + assistant persistidos en una transacción; mock determinista, no llama a red |
| Auditoría | Parcial | Eventos login/logout/session/message; revisar que fallo de auditoría no se silencie y completar metadatos |
| OpenAPI | Implementado inicial | Login, logout, sessions y messages documentados; validar contrato automáticamente |
| Tests | Parcial | Unit tests para KDF, middleware sin token y mock; faltan integración DB, aislamiento multiusuario y reinicio |
| Rate limiting / recuperación de cuenta | Pendiente | No exponer públicamente hasta implementar |
| Streaming y cursor opaco | Pendiente | La API actual devuelve respuesta síncrona y limit simple |
| Cliente web React | Pendiente | Fuera de esta entrega de backend |

### Criterios de aceptación pendientes para cerrar Sprint 1
1. Tests de integración sobre PostgreSQL real: bootstrap, login, logout/revocación, CRUD de sesión y mensajes.
2. Usuario A no puede leer ni escribir sesiones de usuario B.
3. Diez mensajes sobreviven reinicio de servidor y DB; orden secuencial sin duplicación.
4. Fallos de persistencia/auditoría no se presentan como éxito.
5. Rate limiting para login, límites de request y paginación estable.
6. CI verde, validación OpenAPI y pruebas de contrato.
7. Probar instalación y flujo completo en Windows 11/WSL2.

## Sprint 1.1 — Hardening del Core (en curso)

Este sprint no amplía el alcance funcional. Cierra las brechas de aceptación del Sprint 1 antes de memoria, herramientas o proveedores LLM reales.

| Entregable | Estado | Evidencia / pendiente |
|---|---|---|
| Auditoría del intercambio de mensajes | En implementación | El evento `message.exchange` se escribe dentro de la misma transacción que los dos mensajes; si falla, se revierte el intercambio. Pendiente prueba de integración PostgreSQL que fuerce fallo de auditoría. |
| Auditoría fail-closed en login/logout/creación de sesión | Implementado, pruebas pendientes | Operaciones y auditoría comparten transacción; fallos devuelven error y revierten. Falta prueba PostgreSQL que fuerce fallo de auditoría. |
| Integración PostgreSQL y aislamiento multiusuario | Parcial | Runner de migraciones ampliado para rate limits; test de ciclo de migraciones actualizado. Faltan pruebas HTTP multiusuario, auditoría fail-closed y reinicio. |
| Rate limiting persistente y límites de request | Parcial | Login: ventana fija de 5 intentos/minuto por IP, PostgreSQL y 429 + Retry-After. Falta cobertura de rutas autenticadas, limpieza de buckets y pruebas concurrentes. |
| Paginación por cursor opaco | Implementado, pruebas pendientes | Cursor de secuencia codificado en base64url, orden cronológico y contrato OpenAPI actualizado. El cursor no es un token de autorización; ownership sigue aplicándose en SQL. |
| Validación automática OpenAPI / contratos | Pendiente | CI debe fallar ante contrato inválido o divergencia. |
| Validación Windows 11/WSL2 | Pendiente | Requiere ejecución en el equipo destino. |

No se declara Sprint 1.1 completo hasta que cada fila tenga pruebas reproducibles y CI verde sobre el SHA final.

## Límites de seguridad
- No desplegar públicamente en este estado.
- No hay aún Tool Gateway, Policy Engine general ni herramientas con efectos externos.
- No habilitar agentes, comandos arbitrarios, nodos, IoT real, cloud o memoria vectorial productiva.
- FastAPI no se elimina hasta paridad funcional, de autorización y contrato demostrada.

## Riesgos/decisiones pendientes
- Definir recuperación segura del propietario y rate limiting persistente.
- Definir retención/borrado de mensajes y auditoría.
- Añadir backup/restore y fijar RPO/RTO antes de mover datos fuera del equipo local.
