package sqlite

import "context"

type ReplaySource struct {
	ID, Seed, Content, Environment, ManifestHash string
}

func (s *Store) ReplaySource(ctx context.Context, id string) (ReplaySource, error) {
	var source ReplaySource
	var status string

	err := s.db.QueryRowContext(ctx, `SELECT r.id,r.seed,coalesce(r.manifest_snapshot,m.content),r.environment_snapshot,m.sha256,r.status
 FROM runs r JOIN manifests m ON r.manifest_id=m.id WHERE r.id=?`, id).Scan(
		&source.ID, &source.Seed, &source.Content, &source.Environment, &source.ManifestHash, &status)
	if err != nil {
		return source, err
	}

	if status == "RUNNING" || status == "PENDING" {
		return source, ErrRunning
	}

	return source, nil
}
