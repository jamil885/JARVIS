# J.A.R.V.I.S.

JARVIS es una plataforma personal de IA híbrida, modular y orientada a herramientas, memoria persistente y nodos autorizados. Este repositorio contiene el **núcleo en construcción**; el andamiaje no debe confundirse con el producto completo descrito en los documentos de arquitectura.

## Decisiones arquitectónicas

- **Go:** API, orquestación, registro de herramientas, políticas y comunicación con nodos.
- **Python:** componente especializado opcional para IA, audio, visión y bibliotecas que lo requieran; FastAPI permanece como referencia temporal.
- **C++:** solo interfaces nativas o módulos cuyo cuello de botella haya sido medido.
- **Datos:** PostgreSQL como fuente de verdad; pgvector será un índice derivado, nunca sustituto de ACL.
- **Cliente:** React + TypeScript (previsto).
- **Arquitectura:** monolito modular, local primero e híbrido bajo clasificación y controles.
- **API:** REST JSON bajo `/api/v1`, contrato OpenAPI 3.1 en `docs/openapi.yaml`.

La decisión de Go está registrada en [ADR-0001](docs/ADR-0001-go-core.md). Python no se retira hasta alcanzar equivalencia funcional y superar pruebas de contrato, autorización e integración.

## Requisitos

- Go (versión indicada en `go.mod`)
- Docker Engine / Docker Desktop con integración WSL2
- PostgreSQL mediante el Compose del repositorio
- Python 3.11+ solo para mantener y probar el componente FastAPI existente

## PostgreSQL local

Desde la raíz:

```bash
cp infrastructure/.env.example infrastructure/.env
# Define JARVIS_DB_PASSWORD con una contraseña local fuerte.
docker compose -f infrastructure/compose.yaml up -d
```

PostgreSQL se publica solo en loopback (`127.0.0.1:5432`). No expongas este puerto a la red.

Configura la conexión para el runner y el servidor:

```bash
export JARVIS_DATABASE_URL='postgres://jarvis:TU_CLAVE@127.0.0.1:5432/jarvis?sslmode=disable'
go run ./cmd/jarvis-migrate up
```

El servidor no aplica migraciones automáticamente. Revisa [la guía de migraciones](docs/DATABASE-MIGRATIONS.md); `down` revierte la última migración y puede eliminar datos.

## Ejecutar el core Go

```bash
go test ./...
go run ./cmd/jarvis-server
```

El servidor escucha por defecto en `127.0.0.1:8080`. Puede configurarse con `JARVIS_LISTEN_ADDR`. El proceso tiene timeouts HTTP explícitos.

```bash
curl -i http://127.0.0.1:8080/api/v1/health/live
curl -i http://127.0.0.1:8080/api/v1/health/ready
```

Liveness comprueba el proceso. Readiness exige `JARVIS_DATABASE_URL` y un ping real a PostgreSQL; devuelve 503 si falta la configuración o la DB no responde. Contrato: [docs/openapi.yaml](docs/openapi.yaml).

## Componente Python transitorio

```bash
cd services/api
python3 -m venv .venv
source .venv/bin/activate
python -m pip install -e '.[dev]'
python -m ruff check jarvis_api tests
python -m pytest -q
```

No se deben añadir nuevas capacidades de producto a FastAPI salvo componentes especializados detrás de una interfaz explícita.

## Identidad y chat local (Sprint 1 fusionado; aceptación pendiente)

Aplica migraciones y crea el primer propietario de forma local y explícita. No existe registro público:

```bash
export JARVIS_DATABASE_URL='postgres://jarvis:TU_CLAVE@127.0.0.1:5432/jarvis?sslmode=disable'
export JARVIS_ADMIN_USERNAME='owner'
read -s JARVIS_ADMIN_PASSWORD
export JARVIS_ADMIN_PASSWORD
go run ./cmd/jarvis-admin create-user
unset JARVIS_ADMIN_PASSWORD
```

Inicia el servidor y autentícate:

```bash
go run ./cmd/jarvis-server
curl -X POST http://127.0.0.1:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"owner","password":"TU_CLAVE"}'
```

El login devuelve un token opaco Bearer con 12 horas de vigencia; el servidor almacena solo su SHA-256. Usa el token en `Authorization: Bearer <token>`. Para crear sesión, enviar mensajes, leer historial y cerrar sesión consulta [OpenAPI](docs/openapi.yaml). El proveedor de conversación es **mock determinista**: no llama a servicios externos ni es todavía un LLM real.

## Seguridad y límites actuales

- Desarrollo local; **no desplegar públicamente**.
- Contraseñas con Argon2id (64 MiB, 3 iteraciones); tokens opacos aleatorios, digest persistido, expiración y revocación.
- Las rutas de sesiones requieren autenticación; ownership se verifica en SQL y la sesión ajena se presenta como 404.
- Bootstrap bloqueado después de crear el primer usuario; no hay registro abierto.
- Rate limiting persistente: login limitado a 5 intentos/minuto por IP y rutas autenticadas a 120 solicitudes/minuto por usuario. Los contadores viven en PostgreSQL; los buckets inactivos por más de 24 horas se limpian oportunísticamente cada 100 solicitudes.
- Historial paginado cronológicamente mediante cursor; ownership se sigue verificando en SQL. El cursor no es un token de autorización.
- Auditoría transaccional fail-closed en login/logout/creación de sesión e intercambio de mensajes; las pruebas PostgreSQL están añadidas y pendientes de CI en el HEAD actual.
- Persistencia del límite verificada recreando el handler; falta una prueba de reinicio real de PostgreSQL y validación local Windows 11/WSL2.
- No hay Tool Gateway ni ejecución de herramientas; no exponer endpoints sensibles a Internet.
- Nunca almacenar tokens en claro ni registrar credenciales, secretos o prompts sensibles.
- Las salidas del modelo no autorizan acciones; las políticas deterministas son independientes del LLM.
- PostgreSQL es la fuente de verdad; índices y embeddings no sustituyen ACL ni procedencia.

## Hoja de ruta

1. **Sprint 0 — Fundaciones:** cerrado en repositorio/CI; validación limpia en Windows 11/WSL2 pendiente en el equipo destino.
2. **Sprint 1 — Core v0.1:** fusionado; aceptación pendiente de integración PostgreSQL, aislamiento multiusuario, recuperación tras reinicio, auditoría fail-closed, rate limiting, cursor y contrato automatizado.
3. **Sprint 1.1 — Hardening:** cerrar las brechas verificables de Sprint 1 antes de ampliar capacidades.
4. **Siguientes hitos:** memoria con procedencia y borrado verificable; Tool Safety; workflows; nodos; clientes y JUDF según SRS/SAD.

Consulta [la hoja de implementación](docs/IMPLEMENTATION-ROADMAP.md) para criterios verificables y estado real. Un requisito solo se marca completado con evidencia reproducible.
