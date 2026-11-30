CREATE TABLE IF NOT EXISTS fishing_day (
    fishing_day_id   SERIAL PRIMARY KEY,
    day              INTEGER,
    month            INTEGER,
    year             INTEGER,
    notes            TEXT,
    assessment       INTEGER,
    id_geographic    INTEGER NOT NULL REFERENCES geographical_location(id),
    fishing_location_type VARCHAR(10) NOT NULL CONSTRAINT chk_fishing_location_type CHECK (fishing_location_type IN ('RIA', 'DOCK', 'SEA')),
    day_tide         INTEGER,
    month_tide       INTEGER,
    year_tide        INTEGER,
    id_windguru_tide INTEGER,
    id_windguru_wind INTEGER,
    created_at       TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP
);

ALTER TABLE fishing_day ADD CONSTRAINT fk_fd_tide
    FOREIGN KEY (day_tide, month_tide, year_tide, id_windguru_tide)
    REFERENCES tide_table(day, month, year, id_windguru);

CREATE TABLE IF NOT EXISTS fishing_day_catch (
    fishing_day_catch_id SERIAL PRIMARY KEY,
    fish_id              INTEGER NOT NULL REFERENCES fish(id),
    fishing_day_id       INTEGER NOT NULL REFERENCES fishing_day(fishing_day_id),
    id_geographic        INTEGER NOT NULL REFERENCES geographical_location(id),
    latitude             NUMERIC(10,7) NOT NULL,
    longitude            NUMERIC(10,7) NOT NULL,
    weight               NUMERIC(10,3),
    sighting_time        VARCHAR(5),
    caught               BOOLEAN NOT NULL DEFAULT FALSE,
    notes                TEXT,
    created_at           TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at           TIMESTAMP
);
