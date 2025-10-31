package dbmanager

import (
	"database/sql"
	configmanager "e-commerce/internal/managers/config-manager"
	"e-commerce/pkg/db"
)

type dbmanager struct {
	db *sql.DB
}

func NewDbmanager(cfg *configmanager.GlobalConfig) (*dbmanager, error) {
	dsn := db.GetMysqlDsn(cfg)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	defer db.Close()
	return &dbmanager{db: db}, nil

}
