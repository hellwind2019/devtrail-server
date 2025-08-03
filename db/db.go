package db

import (


	"github.com/glebarez/sqlite"
	"github.com/hellwind2019/devtrail-server/internal/storer"
	"gorm.io/gorm"
)

type Database struct {
	db *gorm.DB
}

func NewDatabase() (*Database, error) {
	dial := sqlite.Open("devtrail.db?_foreign_keys=on&_journal_mode=WAL")
	db, _ := gorm.Open(dial, &gorm.Config{})
	db.AutoMigrate(&storer.Project{})

	return &Database{db: db}, nil
}

func (d *Database) Close() error {
	sqlDB, err := d.db.DB()
	sqlDB.Close()
	return err
}

func (d *Database) GetDB() *gorm.DB {
	return d.db
}
