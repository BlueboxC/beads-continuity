package graphstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/steveyegge/beads/internal/activity"
	txmemory "github.com/steveyegge/beads/internal/storage/memoryops"
	"github.com/steveyegge/beads/memoryops"
)

// AppendActivity preserves the existing single-event contract, including disabled capture.
func (m *ContinuityMemories) AppendActivity(ctx context.Context, event activity.Event) (bool, error) {
	return m.appendActivities(ctx, []activity.Event{event}, false)
}

// AppendPendingActivity commits a bounded set of durably staged observations.
// Disabled capture is an error so callers never acknowledge uncommitted files.
func (m *ContinuityMemories) AppendPendingActivity(ctx context.Context, events []activity.Event) error {
	_, err := m.appendActivities(ctx, events, true)
	return err
}

func (m *ContinuityMemories) appendActivities(ctx context.Context, events []activity.Event, pending bool) (bool, error) {
	if len(events) == 0 || len(events) > activity.MaxBatch {
		return false, ErrLimitExceeded
	}
	type envelope struct{ key, value string }
	envelopes := make([]envelope, 0, len(events))
	for _, event := range events {
		key, value, err := event.EncodeEnvelope()
		if err != nil {
			return false, err
		}
		envelopes = append(envelopes, envelope{key, value})
	}
	var appended bool
	err := m.store.withTxPolicy(ctx, txPolicy{mayWrite: true, commit: true, activityAppend: &appended}, func(tx *sql.Tx) error {
		setting, _, err := m.resolve(ctx, tx, activity.SettingsKey)
		if err != nil {
			return err
		}
		if pending && !activity.BufferEnabled(setting) {
			return activity.ErrBufferDisabled
		}
		if !activity.CaptureEnabled(setting) {
			return nil
		}
		for i, entry := range envelopes {
			prior, found, err := m.resolve(ctx, tx, entry.key)
			if err != nil {
				return err
			}
			if found {
				if err := events[i].CheckRetry(prior); err != nil {
					return err
				}
				continue
			}
			if !appended {
				if !utf8.ValidString(m.actor) {
					return fmt.Errorf("%w: continuity requires UTF-8", memoryops.ErrValidation)
				}
				if err := m.store.touchCoordination(ctx, tx); err != nil {
					return err
				}
			}
			replaced, err := txmemory.RememberInTx(ctx, tx, entry.key, entry.value)
			if err != nil {
				return err
			}
			if replaced {
				return ErrConflict // A collation match must not replace another observation.
			}
			appended = true
		}
		if appended {
			return m.store.afterStage("continuity-derived")
		}
		return nil
	})
	return err == nil && appended, err
}

func (s *Store) checkActivityAppendCapacity(ctx context.Context, tx *sql.Tx) error {
	limits, err := capacityLimits(s.options.OperationalProfile)
	if err != nil {
		return err
	}
	rows, size, err := continuityReadUsage(ctx, tx)
	if err != nil {
		return err
	}
	// A fresh key strictly grows both dimensions. One exact post-write
	// measurement therefore enforces the same growth policy before commit.
	if rows > limits.RetainedRows || size > limits.RetainedBytes {
		return fmt.Errorf("%w: activity append exceeds retained continuity capacity", ErrLimitExceeded)
	}
	return nil
}

// ReadObservedActivity retains only the requested recent observations. Counts
// and invalid-envelope diagnostics still cover every selected stored event.
func (s *Store) ReadObservedActivity(ctx context.Context, session, turn string, limit int, summariesOnly bool) (activity.View, error) {
	if limit <= 0 || limit > 1000 {
		return activity.View{}, ErrLimitExceeded
	}
	var result activity.View
	err := s.withTx(ctx, false, func(tx *sql.Tx) error {
		if err := checkBinding(ctx, tx, s.options); err != nil {
			return err
		}
		var err error
		result, err = readObservedActivityInTx(ctx, tx, session, turn, limit, summariesOnly)
		return err
	})
	if err != nil {
		return activity.View{}, err
	}
	return result, nil
}

func readObservedActivityInTx(ctx context.Context, tx *sql.Tx, session, turn string, limit int, summariesOnly bool) (activity.View, error) {
	var settings []byte
	err := tx.QueryRowContext(ctx, "SELECT CASE WHEN OCTET_LENGTH(value)<=? THEN value ELSE NULL END FROM config WHERE `key`=?", activity.MaxRecord, txmemory.StorageKey(activity.SettingsKey)).Scan(&settings)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return activity.View{}, err
	}
	prefix := txmemory.StorageKey(activity.Prefix + "event/")
	rows, err := tx.QueryContext(ctx, "SELECT `key`,CASE WHEN OCTET_LENGTH(value)<=? THEN value ELSE NULL END FROM config WHERE BINARY LEFT(`key`,CHAR_LENGTH(?))=BINARY ?", activity.MaxRecord, prefix, prefix)
	if err != nil {
		return activity.View{}, err
	}
	defer rows.Close()
	var readErr error
	iterator := func(yield func(string, string) bool) {
		for rows.Next() {
			var key string
			var value []byte
			if readErr = rows.Scan(&key, &value); readErr != nil {
				return
			}
			if !yield(strings.TrimPrefix(key, txmemory.StorageKey("")), string(value)) {
				return
			}
		}
		readErr = rows.Err()
	}
	result := activity.ReadRows(string(settings), iterator, session, turn, limit, summariesOnly)
	if err := errors.Join(readErr, rows.Close()); err != nil {
		return activity.View{}, err
	}
	return result, nil
}
