-- Permite duplicados por nombre, pero impide que exista mas de un pez con el mismo (name, site)
ALTER TABLE fish
    ADD CONSTRAINT uk_fish_name_site UNIQUE (name, site);