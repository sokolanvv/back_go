CREATE TABLE IF NOT EXISTS sites (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    address TEXT NOT NULL,
    client_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
    timezone TEXT NOT NULL DEFAULT 'Asia/Vladivostok',
    trans_gaz_phone TEXT NOT NULL,
    link_timeout_sec INT NOT NULL
    DEFAULT 300 CHECK (link_timeout_sec BETWEEN 60 AND 86400),
    device_fault_delay_sec INT NOT NULL
    DEFAULT 60 CHECK (device_fault_delay_sec BETWEEN 0 AND 3600),
    refill_soon_days DOUBLE PRECISION NOT NULL
    DEFAULT 5 CHECK (refill_soon_days BETWEEN 0 AND 60),
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXIST idx_sites_client_id
ON sites(client_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS gateways (
    site_id TEXT PRIMARY KEY REFERENCES sites(id) ON DELETE CASCADE,
    gateway_id TEXT UNIQUE NOT NULL,
    last_seen_at TIMESTAMPTZ,
    lwt_offline BOOLEAN NOT NULL DEFAULT FALSE,
    power TEXT NOT NULL DEFAULT 'unknown'
    CHECK (power IN ('mains', 'battery', 'unknown')),
    vin_v DOUBLE PRECISION,
    rssi_dbm INT,
    buffer_depth INT,
    agent_version TEXT
);
