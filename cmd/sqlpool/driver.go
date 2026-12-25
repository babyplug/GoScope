package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"sync/atomic"
)

// Each pool gets its own connector. No driver registration or external DB.
type simulator struct {
	service func(context.Context) error
	calls   atomic.Int64
	open    atomic.Int64
}

type connection struct{ sim *simulator }

func (s *simulator) Driver() driver.Driver            { return s }
func (s *simulator) Open(string) (driver.Conn, error) { return s.Connect(context.Background()) }
func (s *simulator) Connect(ctx context.Context) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.open.Add(1)
	return &connection{sim: s}, nil
}

func (c *connection) Close() error { c.sim.open.Add(-1); return nil }
func (*connection) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare unsupported")
}
func (*connection) Begin() (driver.Tx, error) { return nil, errors.New("transactions unsupported") }
func (c *connection) ExecContext(ctx context.Context, _ string, _ []driver.NamedValue) (driver.Result, error) {
	c.sim.calls.Add(1)
	if err := c.sim.service(ctx); err != nil {
		return nil, err
	}
	return driver.RowsAffected(1), nil
}

func (s *simulator) pool(limit int) *sql.DB {
	db := sql.OpenDB(s)
	db.SetMaxOpenConns(limit)
	db.SetMaxIdleConns(limit)
	return db
}

// Check logical leases before shutdown and physical handles afterwards.
func (s *simulator) shutdown(db *sql.DB) error {
	inUse := db.Stats().InUse
	err := db.Close()
	if n := s.open.Load(); inUse != 0 || n != 0 {
		return errors.Join(err, fmt.Errorf("InUse before close=%d, driver handles after close=%d", inUse, n))
	}
	return err
}
