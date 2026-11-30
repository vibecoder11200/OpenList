package db

import (
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type poolProbe struct {
	ID   uint `gorm:"primarykey"`
	Name string
}

func (poolProbe) TableName() string { return "x_pool_probe" }

// A connection can come back to the pool while sqlite still counts it as
// inside a transaction; every later write on it is rejected. Resetting the
// idle connections must let the next write through.
func TestDropIdleConnectionsRecoversFromStaleTransaction(t *testing.T) {
	previous := db
	t.Cleanup(func() { db = previous })

	d, err := gorm.Open(
		sqlite.Open(t.TempDir()+"/pool.db?_pragma=busy_timeout(1000)&_txlock=immediate"),
		&gorm.Config{Logger: logger.Discard},
	)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	sqlDB, err := d.DB()
	if err != nil {
		t.Fatalf("sql db: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	db = d

	if err := d.AutoMigrate(&poolProbe{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// Leave the only pooled connection inside a transaction.
	if err := d.Exec("BEGIN IMMEDIATE").Error; err != nil {
		t.Fatalf("begin: %v", err)
	}

	err = d.Save(&poolProbe{Name: "poisoned"}).Error
	if err == nil || !strings.Contains(err.Error(), "cannot start a transaction within a transaction") {
		t.Fatalf("expected a stale transaction error, got %v", err)
	}

	DropIdleConnections()

	if err := d.Save(&poolProbe{Name: "recovered"}).Error; err != nil {
		t.Fatalf("save after resetting idle connections: %v", err)
	}
}
