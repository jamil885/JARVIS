# J.A.R.V.I.S.

JARVIS es una plataforma personal de IA híbrida, modular y orientada a herramientas, memoria persistente y nodos autorizados. Este repositorio contiene el **núcleo en construcción**; no debe confundirse el andamiaje actual con el producto completo descrito en los documentos de arquitectura.

## Estado actual

- **Backend/core principal: Go.** Será responsable de la API, orquestación, registro de herramientas, políticas de acceso y comunicación con nodos.
- **Python:** componente especializado y opcional para IA, audio, visión, experimentación y bibliotecas que lo requieran. FastAPI permanece temporalmente como referencia durante la migración gradual.
- **C++:** reservado para interfaces nativas o módulos cuyo cuello de botella de rendimiento haya sido medido.
- **Datos:** PostgreSQL es la fuente de verdad transaccional; pgvector será un índice semántico y nunca sustituirá controles de acceso.
- **Cliente:** React + TypeScript (previsto).
- **Despliegue:** local primero, con evolución híbrida local/nube bajo clasificación y política de datos.
- **Estilo:** monolito modular con interfaces explícitas. No se dividirá en microservicios sin una necesidad demostrada.

La decisión de Go está registrada en [ADR-0001](docs/ADR-0001-go-core.md). La migración desde FastAPI es gradual: Python no se retira hasta alcanzar equivalencia funcional y superar pruebas de contrato, autorización e integración.

## Estructura actual

```text
cmd/jarvis-server/       Entrada del servidor Go
internal/httpapi/        HTTP API Go (salud, request ID y errores)
services/api/            API FastAPI heredada/referencia temporal
infrastructure/          Docker Compose y configuración local de PostgreSQL
migrations/              Migraciones SQL versionadas
docs/                    ADR y guía de implementación/migraciones
```

## Requisitos de desarrollo

- Go (versión indicada en `go.mod`)
- Docker Engine / Docker Desktop con integración WSL2
- PostgreSQL mediante el Compose del repositorio
- Python 3.11+ solo para mantener y probar el componente FastAPI existente

## Base de datos local

```bash
cd infrastructure
cp .env.example .env
# Define una contraseña local fuerte en .env; nunca la subas al repositorio.
docker compose up -d
```

La configuración Compose publica PostgreSQL solo en loopback. Mantén esa restricción en desarrollo.

## Ejecutar el servidor Go

Desde la raíz:

```bash
go test ./...
go run ./cmd/jarvis-server
```

El servidor inicial escucha en `127.0.0.1:8080`. Comprobación básica:

```bash
curl http://127.0.0.1:8080/api/v1/health/live
curl http://127.0.0.1:8080/api/v1/health/ready
```

Readiness debe permanecer cerrada (503) hasta que las dependencias reales, incluida PostgreSQL, estén conectadas y verificadas.

## Migraciones

El esquema inicial versionado se encuentra en `migrations/`. La guía de orden, ejecución, rollback y estado de implementación está en [docs/DATABASE-MIGRATIONS.md](docs/DATABASE-MIGRATIONS.md).

El runner Go registra versiones y SHA-256 de cada migración en `schema_migrations`, ejecuta cada archivo dentro de una transacción y toma un advisory lock para serializar ejecuciones. Rechaza migraciones aplicadas cuyo checksum haya cambiado.

Con PostgreSQL activo y `JARVIS_DATABASE_URL` configurada:
```bash
export JARVIS_DATABASE_URL='postgres://jarvis:TU_CLAVE@127.0.0.1:5432/jarvis?sslmode=disable'
go run ./cmd/jarvis-migrate up
# Revierte solo la última migración; la inicial elimina tablas y datos.
go run ./cmd/jarvis-migrate down
```

No ejecutes `down` sobre datos que quieras conservar. El servidor no ejecuta migraciones automáticamente al arrancar.

## Componente Python (transitorio)

```bash
cd services/api
python3 -m venv .venv
source .venv/bin/activate
python -m pip install -e '.[dev]'
python -m ruff check jarvis_api tests
python -m pytest -q
```

Los endpoints FastAPI actuales son una referencia temporal, no el backend estratégico. No se deben añadir nuevas capacidades de producto a Python salvo que sean especializadas y estén detrás de una interfaz explícita.

## Seguridad y límites

- El estado actual es de desarrollo local; **no desplegar públicamente**.
- No hay todavía una implementación completa de identidad, sesiones, autorización persistente ni Tool Gateway.
- No exponer endpoints sensibles hasta implementar autenticación, autorización por recurso/acción, auditoría y pruebas negativas.
- Los tokens de sesión se almacenan como digest, nunca en claro; los hashes de contraseñas deben usar un algoritmo de derivación resistente y parámetros revisables.
- Las salidas de modelos no autorizan acciones. Toda operación debe pasar por políticas deterministas.
- No registrar contraseñas, tokens, prompts sensibles ni secretos.
- PostgreSQL es la fuente de verdad; embeddings e índices derivados no sustituyen ACL ni procedencia.

## Hoja de ruta inmediata

1. **Sprint 0 — Fundaciones:** Go core, configuración reproducible, PostgreSQL, migraciones versionadas, CI de formato/tests/esquema y contratos API.
2. **Sprint 1 — Core v0.1:** identidad local, sesiones y mensajes persistentes, proveedor de modelo intercambiable (mock primero), auditoría correlacionada, autorización y pruebas de recuperación tras reinicio.
3. **Siguientes hitos:** memoria con procedencia y borrado verificable; herramientas seguras; nodos; clientes y JUDF según SRS.

Los requisitos y criterios de aceptación se mantienen en los documentos JARVIS-SRS, SAD, SEC, DATA y API. Consulta [la guía de implementación](docs/IMPLEMENTATION-ROADMAP.md) para el desglose verificable y el estado real de cada entrega.
