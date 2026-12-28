//go:build cgo

package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mattn/go-sqlite3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openSQLiteDialector(dsn string) gorm.Dialector {
	return sqlite.Dialector{DriverName: panelSQLiteDriver, DSN: dsn}
}

func openSQLiteDB(dsn string) (*sql.DB, error) {
	return sql.Open("sqlite3", dsn)
}

// IsSQLiteConstraint reports a constraint error from the panel's SQLite driver.
func IsSQLiteConstraint(err error) bool {
	var target sqlite3.Error
	return errors.As(err, &target) && target.Code == sqlite3.ErrConstraint
}

// IsSQLiteUniqueConstraint reports a SQLite UNIQUE constraint error.
func IsSQLiteUniqueConstraint(err error) bool {
	var target sqlite3.Error
	return errors.As(err, &target) && target.ExtendedCode == sqlite3.ErrConstraintUnique
}

// IsSQLiteRetryable reports a SQLite lock or interruption that can be retried.
func IsSQLiteRetryable(err error) bool {
	var target sqlite3.Error
	return errors.As(err, &target) &&
		(target.Code == sqlite3.ErrBusy || target.Code == sqlite3.ErrLocked || target.Code == sqlite3.ErrInterrupt)
}

// SetSQLiteVariableLimit sets the maximum number of bind variables on conn.
func SetSQLiteVariableLimit(conn *sql.Conn, limit int) error {
	return conn.Raw(func(raw any) error {
		sc, ok := raw.(*sqlite3.SQLiteConn)
		if !ok {
			return fmt.Errorf("unexpected SQLite connection type %T", raw)
		}
		sc.SetLimit(sqlite3.SQLITE_LIMIT_VARIABLE_NUMBER, limit)
		return nil
	})
}

func backupSQLiteConn(ctx context.Context, sourceConn *sql.Conn, dstPath string) error {
	destinationDB, err := sql.Open("sqlite3", dstPath)
	if err != nil {
		return err
	}
	defer destinationDB.Close()

	destinationConn, err := destinationDB.Conn(ctx)
	if err != nil {
		return err
	}
	defer destinationConn.Close()

	return sourceConn.Raw(func(sourceDriver any) error {
		source, ok := sourceDriver.(*sqlite3.SQLiteConn)
		if !ok {
			return fmt.Errorf("unexpected SQLite source connection type %T", sourceDriver)
		}
		return destinationConn.Raw(func(destinationDriver any) error {
			destination, ok := destinationDriver.(*sqlite3.SQLiteConn)
			if !ok {
				return fmt.Errorf("unexpected SQLite destination connection type %T", destinationDriver)
			}
			backup, err := destination.Backup("main", source, "main")
			if err != nil {
				return err
			}
			finished := false
			defer func() {
				if !finished {
					_ = backup.Finish()
				}
			}()
			for {
				done, err := backup.Step(backupSQLiteStepPages())
				if err != nil {
					return err
				}
				if done {
					finished = true
					return backup.Finish()
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(10 * time.Millisecond):
				}
			}
		})
	})
}

func disableSQLiteAttachedDBs(conn *sql.Conn) error {
	return conn.Raw(func(driverConn any) error {
		sc, ok := driverConn.(*sqlite3.SQLiteConn)
		if !ok {
			return fmt.Errorf("unexpected sqlite driver connection %T", driverConn)
		}
		sc.SetLimit(sqlite3.SQLITE_LIMIT_ATTACHED, 0)
		return nil
	})
}
