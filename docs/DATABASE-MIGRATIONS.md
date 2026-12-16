# Migraciones de base de datos

## Principios

- PostgreSQL es la fuente de verdad transaccional.
- Los cambios de esquema se versionan en `migrations/`; no modificar migraciones ya aplicadas, crear una nueva.
- Cada cambio debe tener `*.up.sql` y `*.down.sql` cuando la reversión sea segura.
- Las escrituras de conversación deben ser transaccionales.
- Toda consulta de sesión/mensaje debe estar acotada por el propietario autenticado. pgvector nunca sustituye ACL.
- IDs UUID son generados por la aplicación; los timestamps se guardan como `timestamptz` UTC.
- Antes de una migración destructiva: backup verificado y plan de rollback. No asumir que `down` recupera datos eliminados.
- No guardar contraseñas ni tokens de sesión en claro.

## Migración inicial

`000001_initial_core_schema.up.sql` crea:

- `users`: identidad local y hash de contraseña.
- `sessions`: sesiones propiedad de un usuario y digest del token de sesión.
- `messages`: mensajes ordenados por sesión y ligados al mismo propietario.
- `audit_events`: registro correlacionable de eventos.

El esquema no implementa por sí solo el flujo de login, la derivación/verificación de contraseñas, middleware, autorización HTTP ni inmutabilidad de auditoría. Esas garantías deben implementarse en Go y en los permisos de DB.

## Aplicación manual inicial (desarrollo)

Con PostgreSQL levantado mediante `infrastructure/compose.yaml`, ejecutar el SQL `up` con un cliente PostgreSQL conectado a la base `jarvis`. La ejecución debe detenerse ante cualquier error. Registrar el identificador aplicado en la tabla de control del runner elegido antes de automatizar despliegues.

**Estado:** esta rama añade los archivos SQL; no afirma que hayan sido aplicados a una instancia real. El runner de migraciones, tabla de versiones, comprobación de checksum, integración con CI y pruebas up/down quedan como trabajo inmediato de Sprint 0.

## Política de rollback

- `down` de la migración inicial elimina las tablas y por tanto los datos: solo usar en una base local descartable.
- En producción futura, preferir migraciones expand/contract y correcciones hacia delante.
- No ejecutar rollback automático de migraciones destructivas tras un despliegue.
