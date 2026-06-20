CREATE EXTENSION IF NOT EXISTS postgis;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'access_type') THEN
    CREATE TYPE access_type AS ENUM (
      'public',
      'private',
      'permission_required',
      'unknown'
    );
  END IF;
END
$$;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'tree_status') THEN
    CREATE TYPE tree_status AS ENUM (
      'pending',
      'verified',
      'hidden',
      'rejected'
    );
  END IF;
END
$$;

CREATE TABLE IF NOT EXISTS species (
  id BIGSERIAL PRIMARY KEY,
  common_name TEXT NOT NULL,
  scientific_name TEXT,
  category TEXT, -- fruit, nut, berry, herb, mushroom, etc.
  notes TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS users (
  id BIGSERIAL PRIMARY KEY,
  email TEXT UNIQUE,
  display_name TEXT,
  role TEXT NOT NULL DEFAULT 'user', -- user, moderator, admin
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS trees (
  id BIGSERIAL PRIMARY KEY,

  species_id BIGINT REFERENCES species(id),
  created_by BIGINT REFERENCES users(id),

  common_name TEXT NOT NULL,
  scientific_name TEXT,

  latitude DOUBLE PRECISION NOT NULL,
  longitude DOUBLE PRECISION NOT NULL,

  geom geography(Point, 4326)
    GENERATED ALWAYS AS (
      ST_SetSRID(ST_MakePoint(longitude, latitude), 4326)::geography
    ) STORED,

  address_hint TEXT,
  neighborhood TEXT,

  access access_type NOT NULL DEFAULT 'unknown',
  status tree_status NOT NULL DEFAULT 'pending',

  fruiting_months INT[],

  description TEXT,
  notes TEXT,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  CONSTRAINT valid_latitude CHECK (latitude BETWEEN -90 AND 90),
  CONSTRAINT valid_longitude CHECK (longitude BETWEEN -180 AND 180)
);

CREATE INDEX IF NOT EXISTS idx_trees_geom ON trees USING GIST (geom);
CREATE INDEX IF NOT EXISTS idx_trees_status ON trees(status);
CREATE INDEX IF NOT EXISTS idx_trees_species_id ON trees(species_id);
CREATE INDEX IF NOT EXISTS idx_trees_common_name ON trees(common_name);

CREATE TABLE IF NOT EXISTS tree_photos (
  id BIGSERIAL PRIMARY KEY,
  tree_id BIGINT NOT NULL REFERENCES trees(id) ON DELETE CASCADE,
  uploaded_by BIGINT REFERENCES users(id),
  image_url TEXT NOT NULL,
  caption TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS observations (
  id BIGSERIAL PRIMARY KEY,
  tree_id BIGINT NOT NULL REFERENCES trees(id) ON DELETE CASCADE,
  observed_by BIGINT REFERENCES users(id),

  observed_at DATE NOT NULL DEFAULT CURRENT_DATE,

  fruit_present BOOLEAN,
  ripe BOOLEAN,
  condition TEXT, -- healthy, damaged, gone, inaccessible, etc.
  notes TEXT,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS reports (
  id BIGSERIAL PRIMARY KEY,
  tree_id BIGINT NOT NULL REFERENCES trees(id) ON DELETE CASCADE,
  reported_by BIGINT REFERENCES users(id),

  reason TEXT NOT NULL,
  details TEXT,
  resolved BOOLEAN NOT NULL DEFAULT false,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  resolved_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS moderation_events (
  id BIGSERIAL PRIMARY KEY,
  tree_id BIGINT NOT NULL REFERENCES trees(id) ON DELETE CASCADE,
  moderator_id BIGINT REFERENCES users(id),

  old_status tree_status,
  new_status tree_status NOT NULL,
  notes TEXT,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_trees_updated_at ON trees;

CREATE TRIGGER trg_trees_updated_at
BEFORE UPDATE ON trees
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();
