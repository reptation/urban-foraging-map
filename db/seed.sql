INSERT INTO species (common_name, scientific_name, category)
VALUES ('Mulberry', 'Morus', 'berry')
ON CONFLICT DO NOTHING;

INSERT INTO trees (
  species_id,
  common_name,
  scientific_name,
  latitude,
  longitude,
  access,
  status,
  description
)
SELECT
  s.id,
  'Mulberry',
  'Morus',
  35.0456,
  -85.3097,
  'unknown',
  'verified',
  'Seed tree near downtown Chattanooga'
FROM species s
WHERE s.common_name = 'Mulberry'
  AND s.scientific_name = 'Morus'
  AND NOT EXISTS (
    SELECT 1
    FROM trees t
    WHERE t.common_name = 'Mulberry'
      AND t.scientific_name = 'Morus'
      AND t.latitude = 35.0456
      AND t.longitude = -85.3097
  );
