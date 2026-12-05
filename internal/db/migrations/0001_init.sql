CREATE TABLE IF NOT EXISTS sync_runs (
	id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	started_at timestamptz NOT NULL DEFAULT now(),
	finished_at timestamptz,
	status text NOT NULL DEFAULT 'running',
	station_count integer NOT NULL DEFAULT 0,
	error text
);

CREATE TABLE IF NOT EXISTS stations (
	id bigint PRIMARY KEY,
	address text NOT NULL DEFAULT '',
	city text NOT NULL DEFAULT '',
	postal_code text NOT NULL DEFAULT '',
	department text NOT NULL DEFAULT '',
	region text NOT NULL DEFAULT '',
	road_type text NOT NULL DEFAULT '',
	latitude double precision NOT NULL,
	longitude double precision NOT NULL,
	automated_24_7 boolean NOT NULL DEFAULT false,
	services text[] NOT NULL DEFAULT '{}',
	opening_hours jsonb,
	last_seen_run bigint NOT NULL DEFAULT 0,
	updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS stations_geo_idx ON stations (latitude, longitude);
CREATE INDEX IF NOT EXISTS stations_city_idx ON stations (lower(city));
CREATE INDEX IF NOT EXISTS stations_postal_code_idx ON stations (postal_code);

CREATE TABLE IF NOT EXISTS prices (
	station_id bigint NOT NULL REFERENCES stations (id) ON DELETE CASCADE,
	fuel text NOT NULL,
	price numeric(6, 3) NOT NULL CHECK (price > 0),
	updated_at timestamptz,
	PRIMARY KEY (station_id, fuel)
);

CREATE INDEX IF NOT EXISTS prices_fuel_idx ON prices (fuel);
