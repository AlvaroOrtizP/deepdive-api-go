-- Migracion idempotente: puede ejecutarse aunque la columna o la tabla ya
-- existan (por ejemplo, si la columna se creo previamente a mano o via JPA).

CREATE TABLE IF NOT EXISTS bait (
  id SERIAL PRIMARY KEY,
  name VARCHAR(50) NOT NULL,
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NULL DEFAULT NULL,
  CONSTRAINT uk_bait_name UNIQUE (name)
);

-- Cebos iniciales (no falla si ya existen)
INSERT INTO bait (name) VALUES
('Lombriz'),
('Camarón'),
('Choco'),
('Mejillón'),
('Calamar'),
('Señuelo')
ON CONFLICT (name) DO NOTHING;

-- Columna de la captura (idempotente)
ALTER TABLE fishing_day_catch
    ADD COLUMN IF NOT EXISTS id_bait INT NOT NULL;

-- Si la columna ya existia como nullable, se rellena con el primer cebo y se
-- pasa a NOT NULL.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'fishing_day_catch'
          AND column_name = 'id_bait'
          AND is_nullable = 'YES'
    ) THEN
        UPDATE fishing_day_catch SET id_bait = (SELECT MIN(id) FROM bait) WHERE id_bait IS NULL;
        ALTER TABLE fishing_day_catch ALTER COLUMN id_bait SET NOT NULL;
    END IF;
END $$;

-- Foreign key (Postgres no soporta ADD CONSTRAINT IF NOT EXISTS)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fishing_day_catch_ibfk_bait'
          AND conrelid = 'public.fishing_day_catch'::regclass
    ) THEN
        ALTER TABLE fishing_day_catch
            ADD CONSTRAINT fishing_day_catch_ibfk_bait FOREIGN KEY (id_bait) REFERENCES bait (id);
    END IF;
END $$;
