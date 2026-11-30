# Migraciones goose

Este directorio queda preparado en Fase 1 sin SQL todavía. La Fase 7 añadirá
`00001_baseline_schema.sql` como única migración goose idempotente (decisión D9
del plan), con el esquema final de las 16 tablas y las semillas del baseline.

`internal/migrate.Up` ya apunta a este filesystem embebido, así que no hará falta
cambiar el arranque cuando se incorpore el SQL.
