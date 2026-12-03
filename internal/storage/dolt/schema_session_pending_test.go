package dolt

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
)

func TestFailedExternalSchemaInitRetiresSession(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	serverErr := &mysql.MySQLError{Number: 1105, Message: "no root value found in session"}
	mock.ExpectQuery(regexp.QuoteMeta("SELECT DATABASE()")).WillReturnError(serverErr)
	mock.ExpectClose()
	applied, err := initSchemaOnDBWithBootstrapHeal(context.Background(), db, nil, "")
	if applied != 0 || !errors.Is(err, serverErr) {
		t.Fatalf("failed initialization returned %d, %v; want 0 and the original error", applied, err)
	}
	if stats := db.Stats(); stats.OpenConnections != 0 || stats.Idle != 0 {
		t.Fatalf("failed schema session returned to the pool: open=%d idle=%d", stats.OpenConnections, stats.Idle)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
