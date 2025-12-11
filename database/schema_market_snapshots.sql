-- Market Snapshots Table - Real-time market data for monitoring
CREATE TABLE IF NOT EXISTS market_snapshots (
    -- Primary key
    id BIGSERIAL PRIMARY KEY,

    -- Market identification
    condition_id TEXT NOT NULL UNIQUE,
    event_slug TEXT,
    market_slug TEXT,
    title TEXT,
    description TEXT,
    icon TEXT,
    image TEXT,

    -- Price data
    yes_price DECIMAL(10,6),
    no_price DECIMAL(10,6),
    volume_24h DECIMAL(20,2),
    liquidity DECIMAL(20,2),

    -- Market status
    active BOOLEAN DEFAULT true,
    closed BOOLEAN DEFAULT false,
    resolved BOOLEAN DEFAULT false,

    -- Timestamps
    last_updated TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Essential indexes
CREATE INDEX IF NOT EXISTS idx_market_snapshots_condition_id ON market_snapshots(condition_id);
CREATE INDEX IF NOT EXISTS idx_market_snapshots_last_updated ON market_snapshots(last_updated);
CREATE INDEX IF NOT EXISTS idx_market_snapshots_event_slug ON market_snapshots(event_slug);
CREATE INDEX IF NOT EXISTS idx_market_snapshots_active ON market_snapshots(active);
CREATE INDEX IF NOT EXISTS idx_market_snapshots_volume_24h ON market_snapshots(volume_24h);

-- Constraints
ALTER TABLE market_snapshots ADD CONSTRAINT valid_yes_price CHECK (yes_price >= 0 AND yes_price <= 1);
ALTER TABLE market_snapshots ADD CONSTRAINT valid_no_price CHECK (no_price >= 0 AND no_price <= 1);
ALTER TABLE market_snapshots ADD CONSTRAINT valid_volume_24h CHECK (volume_24h >= 0);
ALTER TABLE market_snapshots ADD CONSTRAINT valid_liquidity CHECK (liquidity >= 0);
ALTER TABLE market_snapshots ADD CONSTRAINT valid_price_sum CHECK (yes_price + no_price <= 1.01); -- Allow small rounding errors

-- Enable Realtime for live updates on website
ALTER PUBLICATION supabase_realtime ADD TABLE market_snapshots;
