-- 1. Tablas independientes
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
  updated_at TIMESTAMP NULL DEFAULT NULL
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

-- 2. Tablas con dependencias (Foreign Keys)
CREATE TABLE IF NOT EXISTS dive_day (
  dive_day_id SERIAL PRIMARY KEY,
  day INT NOT NULL,
  beginning VARCHAR(5) NOT NULL,
  "end" VARCHAR(5) NOT NULL,
  notes VARCHAR(500) DEFAULT NULL,
  year INT NOT NULL,
  month INT NOT NULL,
  assessment BOOLEAN NOT NULL,
  id_geographic INT NOT NULL,
  presence_of_jellyfish BOOLEAN NOT NULL DEFAULT FALSE,
  water_visibility BOOLEAN NOT NULL DEFAULT FALSE,
  sea_background BOOLEAN NOT NULL,
  fish_grass BOOLEAN NOT NULL,
  presence_plastic BOOLEAN NOT NULL,
  id_windguru INT DEFAULT NULL,
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT diveday_ibfk_2 FOREIGN KEY (id_geographic) REFERENCES geographical_location (id),
  CONSTRAINT fk_dive_day_tide_table FOREIGN KEY (day, month, year, id_windguru) REFERENCES tide_table (day, month, year, id_windguru)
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
  CONSTRAINT fishing_ibfk_2 FOREIGN KEY (id_geographic) REFERENCES geographical_location (id),
  CONSTRAINT fishing_ibfk_3 FOREIGN KEY (dive_day_id) REFERENCES dive_day (dive_day_id)
);
