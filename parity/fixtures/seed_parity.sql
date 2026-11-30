-- Datos deterministicos para el arnes de paridad (Fase 0).
-- Se ejecuta despues de las migraciones V1..V11 copiadas en este directorio.
-- Solo entorno local de test: no contiene datos de produccion.

INSERT INTO configuration_data (id, id_windguru, ID_AEMET, active) VALUES
  (1, 1, 'AEMET-1', TRUE),
  (2, 2, 'AEMET-2', TRUE)
ON CONFLICT (id) DO NOTHING;

INSERT INTO geographical_location (id, name, site, id_windguru, latitude, longitude, zoom) VALUES
  (1, 'A Coruna', 'RIA', 1, 43.3550000, -8.4050000, 16.5),
  (2, 'Auxiliar', 'DOCK', 2, 43.3600000, -8.4000000, 15.0)
ON CONFLICT (id) DO NOTHING;

INSERT INTO tide_table (
  day, month, year, moon_phase, coefficient0H, coefficient12H,
  morning_high_tide_time, afternoon_high_tide_time,
  morning_low_tide_time, afternoon_low_tide_time,
  historic_name, historic_date, created_at, id_windguru
) VALUES
  (15, 6, 2024, 1, 50, 60, '06:00', '12:00', '00:00', '18:00',
   'baseline', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 1),
  (16, 6, 2024, 1, 55, 65, '06:10', '12:10', '00:10', '18:10',
   'baseline', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 2)
ON CONFLICT (day, month, year, id_windguru) DO NOTHING;

INSERT INTO wind_conditions (
  year, month, day, time_of_day, wind, wind_direction, wind_direction_nm,
  gusts_of_wind, wave_period, wave_direction, wave_direction_nm,
  earth_temperature, condition_code, condition_description, day_of_year,
  historic_name, historic_date, water_temperature, wave_height, created_at, id_windguru
) VALUES
  (2024, 6, 15, 8, 12, 270, 'W', 18.5, 8, 280, 'W', 18, 1, 'Sunny', 167,
   'baseline', CURRENT_TIMESTAMP, 19, 1.5, CURRENT_TIMESTAMP, 1),
  (2024, 6, 15, 13, 15, 280, 'W', 21.0, 9, 290, 'W', 19, 2, 'Cloudy', 167,
   'baseline', CURRENT_TIMESTAMP, 19, 1.8, CURRENT_TIMESTAMP, 1)
ON CONFLICT (year, day_of_year, time_of_day, id_windguru) DO NOTHING;

INSERT INTO fish (
  id, name, site, first_sighting, first_last, start_season, end_season,
  first_life_warning, image_path
) VALUES (
  1, 'Lubina', 'RIA', '15/06', '20/06', '01/01', '31/12', '15/06/2024', NULL
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO fish_sightings (fish_id, sighting_date) VALUES (1, '15/06');

INSERT INTO dive_day (
  dive_day_id, day, beginning, end_time, notes, year, month, assessment,
  id_geographic, presence_of_jellyfish, water_visibility, sea_background,
  fish_grass, presence_plastic, id_windguru, created_at, updated_at
) VALUES
  (1, 15, '10:00', '12:00', 'baseline', 2024, 6, 5,
   1, 1, 1, 2, 3, 2, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
  (2, 16, '10:00', '12:00', 'baseline', 2024, 6, 4,
   2, 1, 2, 2, 2, 1, 2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (dive_day_id) DO NOTHING;

INSERT INTO fishing (
  id, fish_id, notes, caught, weight, latitude, longitude, id_geographic,
  dive_day_id, sighting_time, latitude_img, longitude_img
) VALUES (
  1, 1, 'baseline catch', TRUE, 1.250, 43.3550000, -8.4050000, 1,
  1, '11:30', 43.3550001, -8.4050001
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO fishing_day (
  fishing_day_id, day, month, year, notes, assessment, id_geographic,
  fishing_location_type, day_tide, month_tide, year_tide,
  id_windguru_tide, id_windguru_wind, beginning, end_time
) VALUES
  (1, 15, 6, 2024, 'baseline', 4, 1, 'RIA',
   15, 6, 2024, 1, 1, '09:00', '13:00'),
  (2, 16, 6, 2024, 'baseline', 3, 2, 'DOCK',
   16, 6, 2024, 2, 2, '10:00', '12:00')
ON CONFLICT (fishing_day_id) DO NOTHING;

INSERT INTO fishing_day_catch (
  fishing_day_catch_id, fish_id, fishing_day_id, id_geographic,
  latitude, longitude, weight, sighting_time, caught, notes,
  latitude_img, longitude_img, id_bait
) VALUES (
  1, 1, 1, 1,
  43.3550000, -8.4050000, 2.500, '10:30', TRUE, 'baseline',
  43.3550002, -8.4050002, 1
)
ON CONFLICT (fishing_day_catch_id) DO NOTHING;

-- Identidades usadas por el arnes de paridad. El filtro JWT carga el usuario
-- desde BD, por lo que el "sub" de los tokens debe existir aqui.
INSERT INTO app_role (name) VALUES
  ('ROLE_USER'),
  ('ROLE_ADMIN')
ON CONFLICT (name) DO NOTHING;

INSERT INTO app_user (username, password, enabled, password_change_required) VALUES
  ('parity-user', 'parity-unused-password', TRUE, FALSE),
  ('parity-admin', 'parity-unused-password', TRUE, FALSE)
ON CONFLICT (username) DO NOTHING;

INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM app_user u
CROSS JOIN app_role r
WHERE (u.username = 'parity-user' AND r.name = 'ROLE_USER')
   OR (u.username = 'parity-admin' AND r.name = 'ROLE_ADMIN')
ON CONFLICT DO NOTHING;

-- Los INSERT con id explicito no avanzan las secuencias. Sin este ajuste, el
-- siguiente POST colisionaria con la PK de las filas sembradas.
SELECT setval(pg_get_serial_sequence('configuration_data', 'id'),
              COALESCE((SELECT MAX(id) FROM configuration_data), 1), true);
SELECT setval(pg_get_serial_sequence('fish', 'id'),
              COALESCE((SELECT MAX(id) FROM fish), 1), true);
SELECT setval(pg_get_serial_sequence('fish_sightings', 'id'),
              COALESCE((SELECT MAX(id) FROM fish_sightings), 1), true);
SELECT setval(pg_get_serial_sequence('geographical_location', 'id'),
              COALESCE((SELECT MAX(id) FROM geographical_location), 1), true);
SELECT setval(pg_get_serial_sequence('dive_day', 'dive_day_id'),
              COALESCE((SELECT MAX(dive_day_id) FROM dive_day), 1), true);
SELECT setval(pg_get_serial_sequence('fishing', 'id'),
              COALESCE((SELECT MAX(id) FROM fishing), 1), true);
SELECT setval(pg_get_serial_sequence('fishing_day', 'fishing_day_id'),
              COALESCE((SELECT MAX(fishing_day_id) FROM fishing_day), 1), true);
SELECT setval(pg_get_serial_sequence('fishing_day_catch', 'fishing_day_catch_id'),
              COALESCE((SELECT MAX(fishing_day_catch_id) FROM fishing_day_catch), 1), true);
