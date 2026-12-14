package store

import (
	"context"
	"time"
)

// cvColumns omits extracted_text so list responses stay small; GetCV adds it.
// extraction_error is nullable in SQL but a plain string in Go, so the query
// coalesces it rather than making every scan site handle NULL.
const cvColumns = `id, user_id, original_name, stored_path, mime_type, size_bytes,
	checksum_sha256, extraction_status, COALESCE(extraction_error, '') AS extraction_error,
	extracted_at, created_at`

// CreateCV records a freshly stored file. The stored path is server-generated,
// so it can never point outside the upload directory.
func (s *Store) CreateCV(ctx context.Context, cv CV) (CV, error) {
	row := s.pool.QueryRow(ctx, `
		INSERT INTO cvs (user_id, original_name, stored_path, mime_type, size_bytes,
			checksum_sha256, extraction_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING `+cvColumns,
		cv.UserID, cv.OriginalName, cv.StoredPath, cv.MimeType, cv.SizeBytes,
		cv.Checksum, ExtractionPending)

	var out CV
	if err := row.Scan(&out.ID, &out.UserID, &out.OriginalName, &out.StoredPath,
		&out.MimeType, &out.SizeBytes, &out.Checksum, &out.ExtractionStatus,
		&out.ExtractionError, &out.ExtractedAt, &out.CreatedAt); err != nil {
		// cvs_user_checksum_unique: the same bytes are already on file.
		if isUniqueViolation(err, "cvs_user_checksum_unique") {
			return CV{}, ErrDuplicateCV
		}
		return CV{}, wrapQueryError("create cv", err)
	}
	return out, nil
}

// ListCVs returns a candidate's uploads, newest first, without their text.
func (s *Store) ListCVs(ctx context.Context, userID int64) ([]CV, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+cvColumns+`
		FROM cvs WHERE user_id = $1
		ORDER BY created_at DESC, id DESC`, userID)
	if err != nil {
		return nil, wrapQueryError("list cvs", err)
	}
	defer rows.Close()

	var out []CV
	for rows.Next() {
		var cv CV
		if err := rows.Scan(&cv.ID, &cv.UserID, &cv.OriginalName, &cv.StoredPath,
			&cv.MimeType, &cv.SizeBytes, &cv.Checksum, &cv.ExtractionStatus,
			&cv.ExtractionError, &cv.ExtractedAt, &cv.CreatedAt); err != nil {
			return nil, wrapQueryError("scan cv", err)
		}
		out = append(out, cv)
	}
	return out, rows.Err()
}

// GetCV loads one upload including its extracted text. Ownership is part of
// the query, so another candidate's file is simply not found.
func (s *Store) GetCV(ctx context.Context, userID, id int64) (CV, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT `+cvColumns+`, extracted_text
		FROM cvs WHERE id = $1 AND user_id = $2`, id, userID)

	var cv CV
	if err := row.Scan(&cv.ID, &cv.UserID, &cv.OriginalName, &cv.StoredPath,
		&cv.MimeType, &cv.SizeBytes, &cv.Checksum, &cv.ExtractionStatus,
		&cv.ExtractionError, &cv.ExtractedAt, &cv.CreatedAt, &cv.ExtractedText); err != nil {
		return CV{}, wrapQueryError("get cv", err)
	}
	return cv, nil
}

// SaveCVExtraction stores the text pulled out of a document (or the reason it
// failed). A nil timestamp means extraction has not finished yet.
func (s *Store) SaveCVExtraction(ctx context.Context, id int64, text, status, errMsg string, at *time.Time) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE cvs SET
			extracted_text = $2, extraction_status = $3,
			extraction_error = NULLIF($4, ''), extracted_at = $5
		WHERE id = $1`, id, text, status, errMsg, at)
	if err != nil {
		return wrapQueryError("save cv extraction", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteCV removes the row and returns the stored path so the caller can
// unlink the file from disk.
func (s *Store) DeleteCV(ctx context.Context, userID, id int64) (string, error) {
	var path string
	row := s.pool.QueryRow(ctx,
		`DELETE FROM cvs WHERE id = $1 AND user_id = $2 RETURNING stored_path`, id, userID)
	if err := row.Scan(&path); err != nil {
		return "", wrapQueryError("delete cv", err)
	}
	return path, nil
}
