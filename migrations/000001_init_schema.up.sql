CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TYPE download_status AS ENUM (
    'pending',
    'downloading', 
    'paused',
    'completed',
    'failed',
    'cancelled'
);

CREATE TYPE chunk_status AS ENUM (
    'pending',
    'downloading',
    'completed', 
    'failed'
);

CREATE TABLE downloads (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    url TEXT NOT NULL,
    filename TEXT NOT NULL,
    
    total_size BIGINT,
    downloaded_size BIGINT DEFAULT 0,
    
    status download_status NOT NULL DEFAULT 'pending',
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    
    num_chunks INTEGER DEFAULT 1,
    priority INTEGER DEFAULT 5,
    
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    
    metadata JSONB DEFAULT '{}'::jsonb,
    
    CONSTRAINT valid_size CHECK (total_size IS NULL OR downloaded_size <= total_size),
    CONSTRAINT valid_chunks CHECK (num_chunks > 0)
);


CREATE INDEX idx_downloads_status ON downloads(status);

CREATE INDEX idx_downloads_queue ON downloads(priority, created_at) 
    WHERE status = 'pending';

CREATE TABLE chunks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    
    download_id UUID NOT NULL REFERENCES downloads(id) ON DELETE CASCADE,
    
    chunk_number INTEGER NOT NULL,
    start_byte BIGINT NOT NULL,
    end_byte BIGINT NOT NULL,
    current_size BIGINT DEFAULT 0,
    
    status chunk_status NOT NULL DEFAULT 'pending',
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    
    UNIQUE(download_id, chunk_number)
);

CREATE INDEX idx_chunks_download_id ON chunks(download_id);

CREATE INDEX idx_chunks_incomplete ON chunks(download_id, status)
    WHERE status IN ('pending', 'failed');

CREATE TABLE download_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    download_id UUID NOT NULL REFERENCES downloads(id) ON DELETE CASCADE,
    
    event_type TEXT NOT NULL,
    message TEXT,
    event_data JSONB DEFAULT '{}'::jsonb,
    
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_events_download_id ON download_events(download_id, created_at DESC);


CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_downloads_updated_at
    BEFORE UPDATE ON downloads
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at();

CREATE TRIGGER update_chunks_updated_at
    BEFORE UPDATE ON chunks
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at();


CREATE VIEW download_progress AS
SELECT 
    d.id,
    d.url,
    d.filename,
    d.status,
    d.total_size,
    d.downloaded_size,
    
    CASE 
        WHEN d.total_size > 0 THEN 
            ROUND((d.downloaded_size::NUMERIC / d.total_size::NUMERIC) * 100, 2)
        ELSE 0
    END AS progress_percentage,
    
    COUNT(c.id) FILTER (WHERE c.status = 'completed') AS completed_chunks,
    COUNT(c.id) FILTER (WHERE c.status = 'downloading') AS active_chunks,
    COUNT(c.id) FILTER (WHERE c.status = 'failed') AS failed_chunks,
    COUNT(c.id) AS total_chunks,
    
    d.created_at,
    d.started_at,
    d.completed_at
FROM downloads d
LEFT JOIN chunks c ON d.id = c.download_id
GROUP BY d.id;