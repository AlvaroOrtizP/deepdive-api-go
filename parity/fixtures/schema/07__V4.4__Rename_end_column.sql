DO $$
BEGIN
    -- Comprobamos si la columna 'end' existe en la tabla 'dive_day'
    IF EXISTS (
        SELECT 1 
        FROM information_schema.columns 
        WHERE table_name = 'dive_day' AND column_name = 'end'
    ) THEN
        -- Si existe, le cambiamos el nombre
        ALTER TABLE dive_day RENAME COLUMN "end" TO end_time;
    END IF;
END $$;