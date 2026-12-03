# Migraciones goose

Este directorio contiene la única migración goose del proyecto,
`00001_baseline_schema.sql`, que reproduce el estado final de las migraciones
Flyway V1..V11 (decisión D9 del plan).

La migración es idempotente y se puede aplicar sobre:

- una base vacía;
- una base ya migrada con Flyway (V1..V11);
- una base con migraciones manuales parciales.

No reproduce el historial de Flyway ni ejecuta el `UPDATE ... SET = 1` de V4.3.
Las semillas usan `ON CONFLICT DO NOTHING` y respetan los nombres de cebo ya
existentes. La tabla `flyway_schema_history` se deja intacta; goose usa
`goose_db_version`.

`internal/migrate.Up` apunta a este filesystem embebido y aplica la migración al
arrancar cuando hay `URL` de base de datos.
