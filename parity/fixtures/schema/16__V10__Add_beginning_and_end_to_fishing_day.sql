-- Horario del dia de pesca (par inicio-fin).
-- Se usa "end_time" en lugar de "end" (palabra reservada de Postgres),
-- siguiendo el mismo patron que dive_day (V4.4).
-- DEFAULT '00:00' para las filas existentes; el usuario puede ajustarlo luego.
ALTER TABLE fishing_day
    ADD COLUMN IF NOT EXISTS beginning VARCHAR(5) NOT NULL DEFAULT '00:00',
    ADD COLUMN IF NOT EXISTS end_time VARCHAR(5) NOT NULL DEFAULT '00:00';
