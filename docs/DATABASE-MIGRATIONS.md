# Migraciones de base de datos

## Principios

- PostgreSQL es la fuente de verdad transaccional.
- Los cambios de esquema se versionan en `migrations/`; no modificar migraciones ya aplicadas, crear una nueva.
- Cada cambio debe tener `*.up.sql` y `*.down.sql` cuando la reversión sea segura.
- Las escrituras de conversación deben ser transaccionales.
- Toda consulta de sesión/mensaje debe estar acotada por el propietario autenticado. pgvector nunca sustituye ACL.
- IDs UUID son generados por la aplicación; los timestamps se guardan como `timestamptz` UTC.
- Antes de una migración destructiva: backup verificado y plan de rollback. No asumir que `down` recupera datos eliminados.
- No guardar contraseñas ni tokens de autenticación en claro.

## Migración inicial

`000001_initial_core_schema.up.sql` crea:

- `users`: identidad local y hash de contraseña.
- `auth_sessions`: credenciales de autenticación, con digest SHA-256 de token opaco de alta entropía, expiración y revocación.
- `sessions`: conversaciones propiedad de un usuario; no se mezclan con credenciales de login.
- `messages`: mensajes ordenados por conversación y ligados al mismo propietario mediante FK compuesta.
- `audit_events`: registro correlacionable por request_id/trace_id.

El esquema no implementa por sí solo el bootstrap/login, la derivación/verificación de contraseñas, middleware, autorización HTTP ni inmutabilidad de auditoría. Esas garantías deben implementarse en Go y en los permisos de DB.

## Aplicación inicial

Con PostgreSQL levantado mediante `infrastructure/compose.yaml`, ejecutar el SQL `up` con un cliente PostgreSQL conectado a la base `jarvis`. La ejecución debe detenerse ante cualquier error. Registrar el identificador aplicado en la tabla de control del runner elegido antes de automatizar despliegues.

**Estado:** esta rama añade los archivos SQL; no afirma que hayan sido aplicados a una instancia real. El runner de migraciones, tabla de versiones, comprobación de checksum, integración con CI y pruebas up/down quedan como trabajo inmediato de Sprint 0.

## Política de rollback

- `down` de la migración inicial elimina las tablas y por tanto los datos: solo usar en una base local descartable.
- En producción futura, preferir migraciones expand/contract y correcciones hacia delante.
- No ejecutar rollback automático de migraciones destructivas tras un despliegue.
