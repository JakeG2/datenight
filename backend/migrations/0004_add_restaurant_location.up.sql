ALTER TABLE restaurants
    ADD COLUMN latitude  double precision,
    ADD COLUMN longitude double precision;

UPDATE restaurants SET latitude = 41.9237, longitude = -87.7082 WHERE name = 'Grocery Store Bistro';
UPDATE restaurants SET latitude = 41.8816, longitude = -87.6484 WHERE name = 'Cafe La Tazza';
UPDATE restaurants SET latitude = 41.9213, longitude = -87.6509 WHERE name = 'Sakura Ramen';
UPDATE restaurants SET latitude = 41.8551, longitude = -87.6602 WHERE name = 'El Rincon Taqueria';

INSERT INTO restaurants (name, neighborhood, cuisine, notes, latitude, longitude) VALUES
    ('Osteria Milano', 'West Town', 'Italian', 'Neapolitan pizza and a deep wine list. A reliable springboard for the night.', 41.8916, -87.6686);