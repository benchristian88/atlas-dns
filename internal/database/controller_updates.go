package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/benchristian88/atlas-dns/internal/updates"
)

func (s *Store) ControllerReleaseCache(ctx context.Context) (updates.Cache, error) {
	var value updates.Cache
	err := s.pool.QueryRow(ctx, `SELECT version,release_url,release_notes,COALESCE(checked_at,'epoch'::timestamptz),COALESCE(expires_at,'epoch'::timestamptz),error_code FROM controller_release_cache WHERE singleton`).Scan(&value.Version, &value.ReleaseURL, &value.ReleaseNotes, &value.CheckedAt, &value.ExpiresAt, &value.ErrorCode)
	if errors.Is(err, pgx.ErrNoRows) {
		// Offline backups intentionally omit the cache row.
		return updates.Cache{}, nil
	}
	if err != nil {
		return updates.Cache{}, fmt.Errorf("read controller release cache: %w", err)
	}
	return value, nil
}

func (s *Store) SaveControllerReleaseCache(ctx context.Context, value updates.Cache) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO controller_release_cache
		(singleton, version, release_url, release_notes, checked_at, expires_at, error_code)
		VALUES (true, $1, $2, $3, $4, $5, $6)
		ON CONFLICT (singleton) DO UPDATE SET
			version=EXCLUDED.version, release_url=EXCLUDED.release_url, release_notes=EXCLUDED.release_notes,
			checked_at=EXCLUDED.checked_at, expires_at=EXCLUDED.expires_at, error_code=EXCLUDED.error_code`,
		value.Version, value.ReleaseURL, value.ReleaseNotes, value.CheckedAt, value.ExpiresAt, value.ErrorCode)
	if err != nil {
		return fmt.Errorf("save controller release cache: %w", err)
	}
	return nil
}
