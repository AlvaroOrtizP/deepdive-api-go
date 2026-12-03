-- +goose Up
-- Baseline unico del esquema (decision D9). Reproduce el estado final de las
-- migraciones Flyway V1..V11 en una sola migracion idempotente: se puede aplicar
-- sobre una base vacia, sobre una base ya migrada con Flyway y sobre una base
-- con migraciones manuales parciales sin borrar datos.
--
-- Las valoraciones de dive_day se crean directamente como INTEGER NOT NULL.
-- No se ejecuta el UPDATE ... SET = 1 de V4.3 porque destruiria datos reales.

-- 1. Tablas independientes ---------------------------------------------------

CREATE TABLE IF NOT EXISTS configuration_data (
  id SERIAL PRIMARY KEY,
  id_windguru INT NOT NULL,
  ID_AEMET VARCHAR(30) NOT NULL,
  active BOOLEAN DEFAULT NULL,
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS fish (
  id SERIAL PRIMARY KEY,
  name VARCHAR(60) NOT NULL,
  site VARCHAR(50) NOT NULL,
  first_sighting VARCHAR(5) NOT NULL,
  first_last VARCHAR(5) NOT NULL,
  start_season VARCHAR(5) NOT NULL,
  end_season VARCHAR(5) NOT NULL,
  first_life_warning VARCHAR(10) NOT NULL,
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NULL DEFAULT NULL,
  CONSTRAINT uk_fish_name_site UNIQUE (name, site)
);

CREATE TABLE IF NOT EXISTS geographical_location (
  id SERIAL PRIMARY KEY,
  name VARCHAR(40) NOT NULL,
  site VARCHAR(40) NOT NULL,
  id_windguru INT NOT NULL,
  latitude DECIMAL(10,7) NOT NULL,
  longitude DECIMAL(10,7) NOT NULL,
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NULL DEFAULT NULL
);

CREATE TABLE IF NOT EXISTS tide_table (
  day INT NOT NULL,
  month INT NOT NULL,
  year INT NOT NULL,
  moon_phase INT NOT NULL,
  coefficient0H INT NOT NULL,
  coefficient12H INT NOT NULL,
  morning_high_tide_time VARCHAR(5) NOT NULL,
  morning_high_tide_height VARCHAR(5) DEFAULT NULL,
  afternoon_high_tide_time VARCHAR(5) NOT NULL,
  afternoon_high_tide_height VARCHAR(5) DEFAULT NULL,
  morning_low_tide_time VARCHAR(5) NOT NULL,
  morning_low_tide_height VARCHAR(5) DEFAULT NULL,
  afternoon_low_tide_time VARCHAR(5) NOT NULL,
  afternoon_low_tide_height VARCHAR(5) DEFAULT NULL,
  historic_name VARCHAR(100) DEFAULT NULL,
  historic_date TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  id_windguru INT NOT NULL,
  PRIMARY KEY (day, month, year, id_windguru)
);

CREATE TABLE IF NOT EXISTS wind_conditions (
  year INT NOT NULL,
  month INT NOT NULL,
  day INT NOT NULL,
  time_of_day INT NOT NULL DEFAULT 0,
  wind INT DEFAULT NULL,
  wind_direction INT DEFAULT NULL,
  wind_direction_nm VARCHAR(4) DEFAULT NULL,
  gusts_of_wind DOUBLE PRECISION DEFAULT NULL,
  wave_period INT DEFAULT NULL,
  wave_direction INT DEFAULT NULL,
  wave_direction_nm VARCHAR(4) DEFAULT NULL,
  earth_temperature INT DEFAULT 0,
  condition_code INT DEFAULT NULL,
  condition_description VARCHAR(30) DEFAULT NULL,
  day_of_year INT NOT NULL,
  historic_name VARCHAR(100) DEFAULT NULL,
  historic_date TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  water_temperature INT DEFAULT NULL,
  wave_height DOUBLE PRECISION DEFAULT NULL,
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  id_windguru INT NOT NULL,
  PRIMARY KEY (year, day_of_year, time_of_day, id_windguru)
);

-- 2. Tablas con dependencias -------------------------------------------------

CREATE TABLE IF NOT EXISTS dive_day (
  dive_day_id SERIAL PRIMARY KEY,
  day INT NOT NULL,
  beginning VARCHAR(5) NOT NULL,
  end_time VARCHAR(5) NOT NULL,
  notes VARCHAR(500) DEFAULT NULL,
  year INT NOT NULL,
  month INT NOT NULL,
  assessment INTEGER NOT NULL,
  id_geographic INT NOT NULL,
  presence_of_jellyfish INTEGER NOT NULL,
  water_visibility INTEGER NOT NULL,
  sea_background INTEGER NOT NULL,
  fish_grass INTEGER NOT NULL,
  presence_plastic INTEGER NOT NULL,
  id_windguru INT DEFAULT NULL,
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT diveday_ibfk_2 FOREIGN KEY (id_geographic)
    REFERENCES geographical_location (id),
  CONSTRAINT fk_dive_day_tide_table FOREIGN KEY (day, month, year, id_windguru)
    REFERENCES tide_table (day, month, year, id_windguru)
);

CREATE TABLE IF NOT EXISTS fishing (
  id SERIAL PRIMARY KEY,
  fish_id INT NOT NULL,
  notes VARCHAR(255) NOT NULL,
  caught BOOLEAN NOT NULL,
  weight DECIMAL(6,3) DEFAULT NULL,
  latitude DECIMAL(10,7) NOT NULL,
  longitude DECIMAL(10,7) NOT NULL,
  id_geographic INT NOT NULL,
  dive_day_id INT NOT NULL,
  sighting_time VARCHAR(6) DEFAULT NULL,
  latitude_img DECIMAL(10,7) NOT NULL,
  longitude_img DECIMAL(10,7) NOT NULL,
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NULL DEFAULT NULL,
  CONSTRAINT fishing_ibfk_1 FOREIGN KEY (fish_id) REFERENCES fish (id),
  CONSTRAINT fishing_ibfk_2 FOREIGN KEY (id_geographic)
    REFERENCES geographical_location (id),
  CONSTRAINT fishing_ibfk_3 FOREIGN KEY (dive_day_id)
    REFERENCES dive_day (dive_day_id)
);

CREATE TABLE IF NOT EXISTS fish_sightings (
  id SERIAL PRIMARY KEY,
  fish_id INT NOT NULL,
  sighting_date VARCHAR(5) NOT NULL,
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_fish_sighting_fish FOREIGN KEY (fish_id) REFERENCES fish (id)
);

CREATE TABLE IF NOT EXISTS bait (
  id SERIAL PRIMARY KEY,
  name VARCHAR(50) NOT NULL,
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NULL DEFAULT NULL,
  CONSTRAINT uk_bait_name UNIQUE (name)
);

CREATE TABLE IF NOT EXISTS fishing_day (
  fishing_day_id SERIAL PRIMARY KEY,
  day INTEGER,
  month INTEGER,
  year INTEGER,
  notes TEXT,
  assessment INTEGER,
  id_geographic INTEGER NOT NULL,
  fishing_location_type VARCHAR(10) NOT NULL,
  day_tide INTEGER,
  month_tide INTEGER,
  year_tide INTEGER,
  id_windguru_tide INTEGER,
  id_windguru_wind INTEGER,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP,
  beginning VARCHAR(5) NOT NULL DEFAULT '00:00',
  end_time VARCHAR(5) NOT NULL DEFAULT '00:00',
  CONSTRAINT chk_fishing_location_type
    CHECK (fishing_location_type IN ('RIA', 'DOCK', 'SEA')),
  CONSTRAINT fishing_day_id_geographic_fkey FOREIGN KEY (id_geographic)
    REFERENCES geographical_location (id),
  CONSTRAINT fk_fd_tide FOREIGN KEY (day_tide, month_tide, year_tide, id_windguru_tide)
    REFERENCES tide_table (day, month, year, id_windguru)
);

CREATE TABLE IF NOT EXISTS fishing_day_catch (
  fishing_day_catch_id SERIAL PRIMARY KEY,
  fish_id INTEGER NOT NULL,
  fishing_day_id INTEGER NOT NULL,
  id_geographic INTEGER NOT NULL,
  latitude NUMERIC(10,7) NOT NULL,
  longitude NUMERIC(10,7) NOT NULL,
  weight NUMERIC(10,3),
  sighting_time VARCHAR(5),
  caught BOOLEAN NOT NULL DEFAULT FALSE,
  notes TEXT,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP,
  latitude_img NUMERIC(10,7) NOT NULL,
  longitude_img NUMERIC(10,7) NOT NULL,
  id_bait INTEGER NOT NULL,
  CONSTRAINT fishing_day_catch_fish_id_fkey FOREIGN KEY (fish_id)
    REFERENCES fish (id),
  CONSTRAINT fishing_day_catch_fishing_day_id_fkey FOREIGN KEY (fishing_day_id)
    REFERENCES fishing_day (fishing_day_id),
  CONSTRAINT fishing_day_catch_id_geographic_fkey FOREIGN KEY (id_geographic)
    REFERENCES geographical_location (id),
  CONSTRAINT fishing_day_catch_ibfk_bait FOREIGN KEY (id_bait)
    REFERENCES bait (id)
);

CREATE TABLE IF NOT EXISTS app_role (
  id BIGSERIAL PRIMARY KEY,
  name VARCHAR(50) NOT NULL UNIQUE,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS app_user (
  id BIGSERIAL PRIMARY KEY,
  username VARCHAR(100) NOT NULL UNIQUE,
  password VARCHAR(255) NOT NULL,
  enabled BOOLEAN DEFAULT TRUE,
  password_change_required BOOLEAN DEFAULT TRUE,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_roles (
  user_id BIGINT NOT NULL,
  role_id BIGINT NOT NULL,
  PRIMARY KEY (user_id, role_id),
  CONSTRAINT user_roles_user_id_fkey FOREIGN KEY (user_id) REFERENCES app_user (id),
  CONSTRAINT user_roles_role_id_fkey FOREIGN KEY (role_id) REFERENCES app_role (id)
);

CREATE TABLE IF NOT EXISTS refresh_token (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL,
  token_hash VARCHAR(255) NOT NULL UNIQUE,
  expires_at TIMESTAMP NOT NULL,
  revoked BOOLEAN DEFAULT FALSE,
  ip_address VARCHAR(45),
  user_agent VARCHAR(500),
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT refresh_token_user_id_fkey FOREIGN KEY (user_id) REFERENCES app_user (id)
);

CREATE TABLE IF NOT EXISTS telegram_sent_messages (
  id BIGSERIAL PRIMARY KEY,
  chat_id VARCHAR(100) NOT NULL,
  message_id BIGINT NOT NULL,
  message_type VARCHAR(50) NOT NULL DEFAULT 'FORECAST'
);

-- 3. Columnas anadidas por V4.5, V8, V9, V10 y V11 ---------------------------
-- En una base vacia ya existen por el CREATE TABLE; en bases parciales se
-- anaden aqui. Las columnas de foto se crean con DEFAULT 0 para rellenar filas
-- existentes y despues se les quita el default, igual que el estado final.

ALTER TABLE IF EXISTS fish
  ADD COLUMN IF NOT EXISTS image_path VARCHAR(255) NULL;

ALTER TABLE IF EXISTS geographical_location
  ADD COLUMN IF NOT EXISTS zoom DECIMAL(4,1) NOT NULL DEFAULT 16.5;

ALTER TABLE IF EXISTS fishing_day
  ADD COLUMN IF NOT EXISTS beginning VARCHAR(5) NOT NULL DEFAULT '00:00',
  ADD COLUMN IF NOT EXISTS end_time VARCHAR(5) NOT NULL DEFAULT '00:00';

ALTER TABLE IF EXISTS fishing_day_catch
  ADD COLUMN IF NOT EXISTS latitude_img DECIMAL(10,7) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS longitude_img DECIMAL(10,7) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS id_bait INT;

-- +goose StatementBegin
DO $$
BEGIN
    -- V4.4: rename de "end" a end_time en bases parciales.
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public'
          AND table_name = 'dive_day'
          AND column_name = 'end'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public'
          AND table_name = 'dive_day'
          AND column_name = 'end_time'
    ) THEN
        ALTER TABLE dive_day RENAME COLUMN "end" TO end_time;
    END IF;

    -- V8: las columnas de foto no tienen default en el estado final.
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public'
          AND table_name = 'fishing_day_catch'
          AND column_name = 'latitude_img'
    ) THEN
        ALTER TABLE fishing_day_catch ALTER COLUMN latitude_img DROP DEFAULT;
        ALTER TABLE fishing_day_catch ALTER COLUMN longitude_img DROP DEFAULT;
    END IF;

    -- V8: si una base parcial las tenia nullable, se rellenan y pasan a NOT NULL.
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public'
          AND table_name = 'fishing_day_catch'
          AND column_name = 'latitude_img'
          AND is_nullable = 'YES'
    ) THEN
        UPDATE fishing_day_catch SET latitude_img = 0 WHERE latitude_img IS NULL;
        UPDATE fishing_day_catch SET longitude_img = 0 WHERE longitude_img IS NULL;
        ALTER TABLE fishing_day_catch ALTER COLUMN latitude_img SET NOT NULL;
        ALTER TABLE fishing_day_catch ALTER COLUMN longitude_img SET NOT NULL;
    END IF;
END $$;
-- +goose StatementEnd

-- 4. Indices ----------------------------------------------------------------

CREATE INDEX IF NOT EXISTS idx_fish_sightings_fish_id ON fish_sightings (fish_id);
CREATE INDEX IF NOT EXISTS idx_fish_sightings_date ON fish_sightings (sighting_date);
CREATE INDEX IF NOT EXISTS idx_refresh_token_hash ON refresh_token (token_hash);
CREATE INDEX IF NOT EXISTS idx_refresh_token_user ON refresh_token (user_id);

-- 5. Semillas ---------------------------------------------------------------
-- ON CONFLICT DO NOTHING para no pisar datos existentes. Los nombres de cebo
-- pueden estar en UTF-8 o en la representacion mojibake de Latin-1 (D14), asi
-- que cada nombre acentuado se siembra solo si no existe en ninguna forma.

INSERT INTO app_role (name) VALUES
  ('ROLE_USER'),
  ('ROLE_ADMIN')
ON CONFLICT (name) DO NOTHING;

INSERT INTO app_user (username, password, enabled, password_change_required) VALUES
  ('alorpe', '$2b$10$hCFiQdPlhDzDsg1U5mUlmeW58L3yZup4QEjZXsXjko0Oe78uUNYnC', TRUE, TRUE),
  ('user', '$2b$12$Vv1qQTFHL6cAb5eOpaMrl.dJuU/VvsGnfJYSZNV2XWe.x4k1fK3my', TRUE, FALSE)
ON CONFLICT (username) DO NOTHING;

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM app_user u
JOIN app_role r ON r.name = 'ROLE_ADMIN'
WHERE u.username = 'alorpe'
ON CONFLICT DO NOTHING;

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM app_user u
JOIN app_role r ON r.name = 'ROLE_USER'
WHERE u.username = 'user'
ON CONFLICT DO NOTHING;

INSERT INTO bait (name)
SELECT v.name
FROM (VALUES
  ('Lombriz', NULL::VARCHAR),
  ('Camarón', 'CamarÃ³n'),
  ('Choco', NULL::VARCHAR),
  ('Mejillón', 'MejillÃ³n'),
  ('Calamar', NULL::VARCHAR),
  ('Señuelo', 'SeÃ±uelo')
) AS v(name, alt)
WHERE NOT EXISTS (
  SELECT 1 FROM bait b
  WHERE b.name = v.name OR (v.alt IS NOT NULL AND b.name = v.alt)
)
ON CONFLICT (name) DO NOTHING;

-- V9: si id_bait se anadio a una tabla con filas, se rellena con el primer cebo.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public'
          AND table_name = 'fishing_day_catch'
          AND column_name = 'id_bait'
          AND is_nullable = 'YES'
    ) THEN
        UPDATE fishing_day_catch
        SET id_bait = (SELECT MIN(id) FROM bait)
        WHERE id_bait IS NULL;
        ALTER TABLE fishing_day_catch ALTER COLUMN id_bait SET NOT NULL;
    END IF;
END $$;
-- +goose StatementEnd

-- 6. Restricciones ----------------------------------------------------------
-- Postgres no soporta ADD CONSTRAINT IF NOT EXISTS, asi que cada una se anade
-- solo si no existe ya (bases parciales). En una base vacia ya vienen del
-- CREATE TABLE y estos bloques no hacen nada.

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'uk_fish_name_site' AND conrelid = 'public.fish'::regclass
    ) THEN
        ALTER TABLE fish ADD CONSTRAINT uk_fish_name_site UNIQUE (name, site);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'uk_bait_name' AND conrelid = 'public.bait'::regclass
    ) THEN
        ALTER TABLE bait ADD CONSTRAINT uk_bait_name UNIQUE (name);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'app_role_name_key' AND conrelid = 'public.app_role'::regclass
    ) THEN
        ALTER TABLE app_role ADD CONSTRAINT app_role_name_key UNIQUE (name);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'app_user_username_key' AND conrelid = 'public.app_user'::regclass
    ) THEN
        ALTER TABLE app_user ADD CONSTRAINT app_user_username_key UNIQUE (username);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'refresh_token_token_hash_key'
          AND conrelid = 'public.refresh_token'::regclass
    ) THEN
        ALTER TABLE refresh_token
            ADD CONSTRAINT refresh_token_token_hash_key UNIQUE (token_hash);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'chk_fishing_location_type'
          AND conrelid = 'public.fishing_day'::regclass
    ) THEN
        ALTER TABLE fishing_day ADD CONSTRAINT chk_fishing_location_type
            CHECK (fishing_location_type IN ('RIA', 'DOCK', 'SEA'));
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'diveday_ibfk_2' AND conrelid = 'public.dive_day'::regclass
    ) THEN
        ALTER TABLE dive_day ADD CONSTRAINT diveday_ibfk_2 FOREIGN KEY (id_geographic)
            REFERENCES geographical_location (id);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fk_dive_day_tide_table'
          AND conrelid = 'public.dive_day'::regclass
    ) THEN
        ALTER TABLE dive_day ADD CONSTRAINT fk_dive_day_tide_table
            FOREIGN KEY (day, month, year, id_windguru)
            REFERENCES tide_table (day, month, year, id_windguru);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fishing_ibfk_1' AND conrelid = 'public.fishing'::regclass
    ) THEN
        ALTER TABLE fishing ADD CONSTRAINT fishing_ibfk_1
            FOREIGN KEY (fish_id) REFERENCES fish (id);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fishing_ibfk_2' AND conrelid = 'public.fishing'::regclass
    ) THEN
        ALTER TABLE fishing ADD CONSTRAINT fishing_ibfk_2
            FOREIGN KEY (id_geographic) REFERENCES geographical_location (id);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fishing_ibfk_3' AND conrelid = 'public.fishing'::regclass
    ) THEN
        ALTER TABLE fishing ADD CONSTRAINT fishing_ibfk_3
            FOREIGN KEY (dive_day_id) REFERENCES dive_day (dive_day_id);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fk_fish_sighting_fish'
          AND conrelid = 'public.fish_sightings'::regclass
    ) THEN
        ALTER TABLE fish_sightings ADD CONSTRAINT fk_fish_sighting_fish
            FOREIGN KEY (fish_id) REFERENCES fish (id);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fishing_day_id_geographic_fkey'
          AND conrelid = 'public.fishing_day'::regclass
    ) THEN
        ALTER TABLE fishing_day ADD CONSTRAINT fishing_day_id_geographic_fkey
            FOREIGN KEY (id_geographic) REFERENCES geographical_location (id);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fk_fd_tide' AND conrelid = 'public.fishing_day'::regclass
    ) THEN
        ALTER TABLE fishing_day ADD CONSTRAINT fk_fd_tide
            FOREIGN KEY (day_tide, month_tide, year_tide, id_windguru_tide)
            REFERENCES tide_table (day, month, year, id_windguru);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fishing_day_catch_fish_id_fkey'
          AND conrelid = 'public.fishing_day_catch'::regclass
    ) THEN
        ALTER TABLE fishing_day_catch ADD CONSTRAINT fishing_day_catch_fish_id_fkey
            FOREIGN KEY (fish_id) REFERENCES fish (id);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fishing_day_catch_fishing_day_id_fkey'
          AND conrelid = 'public.fishing_day_catch'::regclass
    ) THEN
        ALTER TABLE fishing_day_catch ADD CONSTRAINT fishing_day_catch_fishing_day_id_fkey
            FOREIGN KEY (fishing_day_id) REFERENCES fishing_day (fishing_day_id);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fishing_day_catch_id_geographic_fkey'
          AND conrelid = 'public.fishing_day_catch'::regclass
    ) THEN
        ALTER TABLE fishing_day_catch ADD CONSTRAINT fishing_day_catch_id_geographic_fkey
            FOREIGN KEY (id_geographic) REFERENCES geographical_location (id);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fishing_day_catch_ibfk_bait'
          AND conrelid = 'public.fishing_day_catch'::regclass
    ) THEN
        ALTER TABLE fishing_day_catch ADD CONSTRAINT fishing_day_catch_ibfk_bait
            FOREIGN KEY (id_bait) REFERENCES bait (id);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'refresh_token_user_id_fkey'
          AND conrelid = 'public.refresh_token'::regclass
    ) THEN
        ALTER TABLE refresh_token ADD CONSTRAINT refresh_token_user_id_fkey
            FOREIGN KEY (user_id) REFERENCES app_user (id);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'user_roles_user_id_fkey'
          AND conrelid = 'public.user_roles'::regclass
    ) THEN
        ALTER TABLE user_roles ADD CONSTRAINT user_roles_user_id_fkey
            FOREIGN KEY (user_id) REFERENCES app_user (id);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'user_roles_role_id_fkey'
          AND conrelid = 'public.user_roles'::regclass
    ) THEN
        ALTER TABLE user_roles ADD CONSTRAINT user_roles_role_id_fkey
            FOREIGN KEY (role_id) REFERENCES app_role (id);
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- La migracion baseline es irreversible a proposito: borrar las tablas
-- destruiria los datos de produccion. Para revertir, restaurar desde backup.
SELECT 1;
