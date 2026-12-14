-- Reverting fails if any row holds a MIME type longer than 64 characters,
-- which is the correct behaviour: those rows cannot be represented again.
ALTER TABLE cvs ALTER COLUMN mime_type TYPE VARCHAR(64);
