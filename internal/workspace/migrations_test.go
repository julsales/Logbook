package workspace

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"testing"
)

func TestEnsureColumnReturnsIterationError(t *testing.T) {
	iterationErr := errors.New("iteration failed")
	driverName := "workspace_iteration_error"
	sql.Register(driverName, iterationErrorDriver{err: iterationErr})

	db, err := sql.Open(driverName, "")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Begin() error = %v", err)
	}
	defer tx.Rollback()

	err = ensureColumn(tx, "notes", "file_status", "TEXT NOT NULL DEFAULT 'ok'")
	if !errors.Is(err, iterationErr) {
		t.Fatalf("ensureColumn() error = %v, want %v", err, iterationErr)
	}
}

type iterationErrorDriver struct {
	err error
}

func (d iterationErrorDriver) Open(string) (driver.Conn, error) {
	return iterationErrorConn{err: d.err}, nil
}

type iterationErrorConn struct {
	err error
}

func (c iterationErrorConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare")
}
func (c iterationErrorConn) Close() error              { return nil }
func (c iterationErrorConn) Begin() (driver.Tx, error) { return iterationErrorTx{}, nil }
func (c iterationErrorConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return &iterationErrorRows{err: c.err}, nil
}

type iterationErrorTx struct{}

func (iterationErrorTx) Commit() error   { return nil }
func (iterationErrorTx) Rollback() error { return nil }

type iterationErrorRows struct {
	err error
}

func (r *iterationErrorRows) Columns() []string {
	return []string{"cid", "name", "type", "notnull", "default", "pk"}
}
func (r *iterationErrorRows) Close() error { return nil }
func (r *iterationErrorRows) Next([]driver.Value) error {
	if r.err == nil {
		return io.EOF
	}
	err := r.err
	r.err = nil
	return err
}
