-- Widen the MIME type column. Some browsers send the full DOCX type
-- (66 characters), which overflowed the original 64 and failed the upload
-- with a database error rather than a clean validation message.
ALTER TABLE cvs ALTER COLUMN mime_type TYPE VARCHAR(128);
