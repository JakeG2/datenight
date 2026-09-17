DELETE FROM restaurants WHERE name = 'Osteria Milano';

ALTER TABLE restaurants
    DROP COLUMN latitude,
    DROP COLUMN longitude;