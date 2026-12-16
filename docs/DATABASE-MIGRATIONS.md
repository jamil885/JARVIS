# Migraciones de base de datos

## Principios

- PostgreSQL es la fuente de verdad transaccional.
- Los cambios de esquema se versionan en `migrations/`; nunca editar una migración ya aplicada.
- Cada migración debe incluir `*.up.sql` y `*.down.sql` cuando la reversión sea segura.
- Las migraciones se ejecutan en transacciones PostgreSQL y se serializan mediante advisory lock.
- `schema_migrations` registra versión, nombre, checksum SHA-256 y fecha de aplicación.
- Si el checksum de una migración aplicada cambia, el runner se detiene. La corrección es una nueva migración, no editar el historial.
- IDs UUID son generados por la aplicación; los timestamps se guardan como `timestamptz`.
- Antes de una migración destructiva: backup verificado y plan de recuperación.
- No guardar contraseñas ni tokens de autenticación en claro.

## Runner Go

El comando `cmd/jarvis-migrate` usa el driver PostgreSQL pgx y la librería estándar `database/sql`.

Requisitos:
- Go según `go.mod`.
- PostgreSQL accesible.
- Variable `JARVIS_DATABASE_URL`.
- Directorio `migrations/` en la raíz o `JARVIS_MIGRATIONS_DIR` configurada.

Aplicar todas las migraciones pendientes:

```bash
export JARVIS_DATABASE_URL='postgres://jarvis:TU_CLAVE@127.0.0.1:5432/jarvis?sslmode=disable'
go run ./cmd/jarvis-migrate up
```

Revertir solo la última migración:

```bash
go run ./cmd/jarvis-migrate down
```

El comando `up` es idempotente: omite versiones aplicadas si el checksum coincide. `down` revierte únicamente la versión aplicada más reciente. Ambos comandos usan transacciones; los errores provocan rollback de la transacción actual. El servidor HTTP no aplica migraciones al iniciar.

## Migración inicial

`000001_initial_core_schema.up.sql` crea:

- `users`: identidad local y hash de contraseña.
- `auth_sessions`: credenciales de autenticación, con digest SHA-256 de token opaco de alta entropía, expiración y revocación.
- `sessions`: conversaciones propiedad de un usuario.
- `messages`: mensajes ordenados por conversación y ligados al mismo propietario mediante FK compuesta.
- `audit_events`: registro correlacionable por request_id/trace_id.

El esquema no implementa por sí solo bootstrap/login, derivación/verificación de contraseñas, middleware, autorización HTTP ni inmutabilidad de auditoría. Esas garantías deben implementarse en Go y en permisos de DB.

## Pruebas

`internal/migrations/postgres_integration_test.go` verifica contra PostgreSQL dedicado:
- aplicación inicial;
- segunda aplicación idempotente;
- existencia de tablas;
- rollback;
- reaplicación.

El test se activa solo cuando existe `JARVIS_TEST_DATABASE_URL`. CI usa una instancia PostgreSQL efímera. Nunca apuntes esta variable a una base con datos reales: el test es destructivo.

## Política de rollback

- `down` de la migración inicial elimina las tablas y por tanto los datos: solo usar en una base local descartable o DB efímera de pruebas.
- En producción futura, preferir migraciones expand/contract y correcciones hacia delante.
- No ejecutar rollback automático de migraciones destructivas tras un despliegue.
