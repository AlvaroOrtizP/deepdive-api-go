CREATE TABLE IF NOT EXISTS fish_sightings (
  id SERIAL PRIMARY KEY,
  fish_id INT NOT NULL,
  sighting_date VARCHAR(5) NOT NULL,
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_fish_sighting_fish FOREIGN KEY (fish_id) REFERENCES fish (id)
);

CREATE INDEX IF NOT EXISTS idx_fish_sightings_fish_id ON fish_sightings (fish_id);
CREATE INDEX IF NOT EXISTS idx_fish_sightings_date ON fish_sightings (sighting_date);
