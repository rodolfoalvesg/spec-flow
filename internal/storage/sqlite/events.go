package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"sync"
)

type changes struct {
	mu   sync.Mutex
	next chan struct{}
}

func (s *Store) Changes() <-chan struct{} {
	s.changes.mu.Lock()
	defer s.changes.mu.Unlock()

	if s.changes.next == nil {
		s.changes.next = make(chan struct{})
	}

	return s.changes.next
}

func (c *changes) notify() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.next != nil {
		close(c.next)
		c.next = nil
	}
}

type Event struct {
	Seq  int64
	Type string
	Data string
}

type Batch struct {
	Events   []Event
	Complete bool
}

var ErrCursor = errors.New("cursor de eventos inválido")

func (s *Store) Events(ctx context.Context, id string, after int64) (Batch, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.status,
 (SELECT coalesce(max(seq),0) FROM events WHERE run_id=r.id),
 coalesce(e.seq,0),coalesce(e.type,''),coalesce(e.payload_json,'')
 FROM runs r LEFT JOIN events e ON e.run_id=r.id AND e.seq>?
 WHERE r.id=? ORDER BY e.seq LIMIT 128`, after, id)
	if err != nil {
		return Batch{}, err
	}

	defer rows.Close()

	var batch Batch
	var status string
	var last int64
	cursor := after

	for rows.Next() {
		var event Event

		if err := rows.Scan(&status, &last, &event.Seq, &event.Type, &event.Data); err != nil {
			return Batch{}, err
		}

		if event.Seq > 0 {
			batch.Events = append(batch.Events, event)
			cursor = event.Seq
		}
	}

	if err := rows.Err(); err != nil {
		return Batch{}, err
	}

	if status == "" {
		return Batch{}, sql.ErrNoRows
	}

	if after < 0 || after > last {
		return Batch{}, ErrCursor
	}

	batch.Complete = status != "RUNNING" && status != "PENDING" && cursor == last

	return batch, nil
}

func (s *Store) Status(ctx context.Context, id string) (string, error) {
	var status string
	err := s.db.QueryRowContext(ctx, "SELECT status FROM runs WHERE id=?", id).Scan(&status)

	return status, err
}
