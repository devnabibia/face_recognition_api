-- Store non-image detection summaries for account history and analytics.
ALTER TABLE recognition_events ADD COLUMN IF NOT EXISTS face_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE recognition_events ADD COLUMN IF NOT EXISTS image_width INTEGER NOT NULL DEFAULT 0;
ALTER TABLE recognition_events ADD COLUMN IF NOT EXISTS image_height INTEGER NOT NULL DEFAULT 0;
