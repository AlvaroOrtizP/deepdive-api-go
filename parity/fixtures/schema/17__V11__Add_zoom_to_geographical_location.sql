-- Zoom por defecto del mapa para cada ubicacion geografica.
-- El valor por defecto (16.5) es el zoom que usa dive-day en su mapa.
-- DEFAULT 16.5 para las filas existentes; el usuario puede ajustarlo luego.
ALTER TABLE geographical_location
    ADD COLUMN IF NOT EXISTS zoom DECIMAL(4,1) NOT NULL DEFAULT 16.5;
