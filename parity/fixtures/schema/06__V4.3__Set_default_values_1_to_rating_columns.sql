ALTER TABLE dive_day ALTER COLUMN assessment DROP DEFAULT;
ALTER TABLE dive_day ALTER COLUMN presence_of_jellyfish DROP DEFAULT;
ALTER TABLE dive_day ALTER COLUMN water_visibility DROP DEFAULT;
ALTER TABLE dive_day ALTER COLUMN sea_background DROP DEFAULT;
ALTER TABLE dive_day ALTER COLUMN fish_grass DROP DEFAULT;
ALTER TABLE dive_day ALTER COLUMN presence_plastic DROP DEFAULT;

ALTER TABLE dive_day ALTER COLUMN assessment TYPE INTEGER USING assessment::INTEGER;
ALTER TABLE dive_day ALTER COLUMN presence_of_jellyfish TYPE INTEGER USING presence_of_jellyfish::INTEGER;
ALTER TABLE dive_day ALTER COLUMN water_visibility TYPE INTEGER USING water_visibility::INTEGER;
ALTER TABLE dive_day ALTER COLUMN sea_background TYPE INTEGER USING sea_background::INTEGER;
ALTER TABLE dive_day ALTER COLUMN fish_grass TYPE INTEGER USING fish_grass::INTEGER;
ALTER TABLE dive_day ALTER COLUMN presence_plastic TYPE INTEGER USING presence_plastic::INTEGER;

UPDATE dive_day SET assessment = 1, presence_of_jellyfish = 1, water_visibility = 1, sea_background = 1, fish_grass = 1, presence_plastic = 1;
