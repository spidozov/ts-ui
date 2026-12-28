//go:build !cgo

package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"net/url"
	"slices"
	"strings"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	moderncsqlite "modernc.org/sqlite"
	moderncLib "modernc.org/sqlite/lib"
)

const nocgoSQLiteDriverName = "sqlite_nocgo"

type sqlite3CompatDriver struct {
	inner driver.Driver
}

func (d *sqlite3CompatDriver) Open(name string) (driver.Conn, error) {
	return d.inner.Open(translateSQLiteDSN(name))
}

func init() {
	moderncsqlite.MustRegisterFunction("xui_ordered_text_digest", &moderncsqlite.FunctionImpl{
		NArgs:         1,
		Deterministic: true,
		MakeAggregate: func(moderncsqlite.FunctionContext) (moderncsqlite.AggregateFunction, error) {
			return &sqliteTextDigest{digest: NewOrderedTextDigest()}, nil
		},
	})
	if slices.Contains(sql.Drivers(), nocgoSQLiteDriverName) {
		return
	}
	probe, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return
	}
	drv := probe.Driver()
	_ = probe.Close()
	sql.Register(nocgoSQLiteDriverName, &sqlite3CompatDriver{inner: drv})
}

type sqliteTextDigest struct {
	digest *OrderedTextDigest
}

func (d *sqliteTextDigest) Step(_ *moderncsqlite.FunctionContext, args []driver.Value) error {
	if value, ok := args[0].(string); ok {
		d.digest.Step(value)
	}
	return nil
}

func (d *sqliteTextDigest) WindowInverse(*moderncsqlite.FunctionContext, []driver.Value) error {
	return errors.New("ordered text digest does not support a sliding window")
}

func (d *sqliteTextDigest) WindowValue(*moderncsqlite.FunctionContext) (driver.Value, error) {
	return d.digest.Done(), nil
}

func (d *sqliteTextDigest) Final(*moderncsqlite.FunctionContext) {}

func openSQLiteDialector(dsn string) gorm.Dialector {
	return sqlite.New(sqlite.Config{
		DriverName: nocgoSQLiteDriverName,
		DSN:        dsn,
	})
}

func openSQLiteDB(dsn string) (*sql.DB, error) {
	return sql.Open(nocgoSQLiteDriverName, dsn)
}

// IsSQLiteConstraint reports a constraint error from the panel's SQLite driver.
func IsSQLiteConstraint(err error) bool {
	return sqlitePrimaryCode(err) == moderncLib.SQLITE_CONSTRAINT
}

// IsSQLiteUniqueConstraint reports a SQLite UNIQUE constraint error.
func IsSQLiteUniqueConstraint(err error) bool {
	var target *moderncsqlite.Error
	return errors.As(err, &target) && target.Code() == moderncLib.SQLITE_CONSTRAINT_UNIQUE
}

// IsSQLiteRetryable reports a SQLite lock or interruption that can be retried.
func IsSQLiteRetryable(err error) bool {
	switch sqlitePrimaryCode(err) {
	case moderncLib.SQLITE_BUSY, moderncLib.SQLITE_LOCKED, moderncLib.SQLITE_INTERRUPT:
		return true
	default:
		return false
	}
}

func sqlitePrimaryCode(err error) int {
	var target *moderncsqlite.Error
	if errors.As(err, &target) {
		return target.Code() & 0xff // SQLite stores the primary code in the low byte.
	}
	return 0
}

// SetSQLiteVariableLimit sets the maximum number of bind variables on conn.
func SetSQLiteVariableLimit(conn *sql.Conn, limit int) error {
	_, err := moderncsqlite.Limit(conn, moderncLib.SQLITE_LIMIT_VARIABLE_NUMBER, limit)
	return err
}

func translateSQLiteDSN(dsn string) string {
	path, rawQuery, found := strings.Cut(dsn, "?")
	if !found || rawQuery == "" {
		return dsn
	}
	q, err := url.ParseQuery(rawQuery)
	if err != nil {
		return dsn
	}
	if v := q.Get("_journal_mode"); v != "" {
		q.Del("_journal_mode")
		q.Add("_pragma", "journal_mode("+v+")")
	}
	if v := q.Get("_busy_timeout"); v != "" {
		q.Del("_busy_timeout")
		q.Add("_pragma", "busy_timeout("+v+")")
	}
	if v := q.Get("_synchronous"); v != "" {
		q.Del("_synchronous")
		q.Add("_pragma", "synchronous("+v+")")
	}
	if v := q.Get("_foreign_keys"); v != "" {
		q.Del("_foreign_keys")
		q.Add("_pragma", "foreign_keys("+v+")")
	}
	if v := q.Get("_fk"); v != "" {
		q.Del("_fk")
		q.Add("_pragma", "foreign_keys("+v+")")
	}
	encoded := q.Encode()
	if encoded == "" {
		return path
	}
	return path + "?" + encoded
}

func backupSQLiteConn(ctx context.Context, sourceConn *sql.Conn, dstPath string) error {
	_, err := sourceConn.ExecContext(ctx, "VACUUM INTO ?", dstPath)
	return err
}

func disableSQLiteAttachedDBs(conn *sql.Conn) error {
	_, err := moderncsqlite.Limit(conn, moderncLib.SQLITE_LIMIT_ATTACHED, 0)
	return err
}
