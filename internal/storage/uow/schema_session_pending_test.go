package uow

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/cenkalti/backoff/v4"
	"github.com/go-sql-driver/mysql"
)

func TestSchemaAttemptRetiresOnlyFailedSessions(t *testing.T) {
	for _, tc := range []struct {
		name      string
		serverErr error
		permanent bool
	}{
		{name: "retryable", serverErr: &mysql.MySQLError{Number: 1213, Message: "serialization failure"}},
		{name: "permanent", serverErr: &mysql.MySQLError{Number: 1105, Message: "no root value found in session"}, permanent: true},
		{name: "success"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = db.Close() })
			statement := mock.ExpectExec(regexp.QuoteMeta("USE `beads`"))
			wantOpen := 1
			if tc.serverErr == nil {
				statement.WillReturnResult(sqlmock.NewResult(0, 0))
			} else {
				statement.WillReturnError(tc.serverErr)
				mock.ExpectClose()
				wantOpen = 0
			}
			provider := &doltSQLProvider{db: db, preview: true}
			err = provider.initSchemaAttempt(context.Background(), "beads", nil)
			var permanent *backoff.PermanentError
			if !errors.Is(err, tc.serverErr) || errors.As(err, &permanent) != tc.permanent {
				t.Fatalf("initialization changed error or retry classification: %v", err)
			}
			if stats := db.Stats(); stats.OpenConnections != wantOpen || stats.Idle != wantOpen {
				t.Fatalf("schema pool after %s: open=%d idle=%d, want %d", tc.name, stats.OpenConnections, stats.Idle, wantOpen)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
