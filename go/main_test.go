package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"slices"
	"strings"
	"testing"
)

type recorder struct {
	driver.Conn
	statements []string
}

func (r *recorder) Connect(context.Context) (driver.Conn, error) { return r, nil }
func (r *recorder) Driver() driver.Driver                        { return nil }
func (r *recorder) Close() error                                 { return nil }
func (r *recorder) Begin() (driver.Tx, error)                    { return r, nil }
func (r *recorder) Commit() error                                { return nil }
func (r *recorder) Rollback() error                              { return nil }

func (r *recorder) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return nil, errors.New("relation does not exist")
}

func (r *recorder) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	r.statements = append(r.statements, query)
	return driver.ResultNoRows, nil
}

func TestRunMigrationsOnEmptyDatabase(t *testing.T) {
	r := &recorder{}
	_ = runMigrations(sql.OpenDB(r))

	find := func(prefix string) int {
		return slices.IndexFunc(r.statements, func(s string) bool { return strings.HasPrefix(s, prefix) })
	}
	schema, versions := find("CREATE SCHEMA"), find("CREATE TABLE myapp.goose_db_version")
	if schema == -1 || versions == -1 || schema > versions {
		t.Fatalf("want the schema, then the version table, got %q", r.statements)
	}
}
