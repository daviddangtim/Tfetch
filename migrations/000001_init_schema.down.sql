
DROP VIEW IF EXISTS download_progress;
DROP TRIGGER IF EXISTS update_chunks_updated_at ON chunks;
DROP TRIGGER IF EXISTS update_downloads_updated_at ON downloads;
DROP FUNCTION IF EXISTS update_updated_at();
DROP TABLE IF EXISTS download_events CASCADE;
DROP TABLE IF EXISTS chunks CASCADE;
DROP TABLE IF EXISTS downloads CASCADE;
DROP TYPE IF EXISTS chunk_status;
DROP TYPE IF EXISTS download_status;
DROP EXTENSION IF EXISTS "uuid-ossp";