package main

import (
	"database/sql"
	"fmt"

	"github.com/go-sql-driver/mysql"
)

func OpenDB() (*sql.DB, error) {
	user, err := GetSecret("DB_USER")
	if err != nil {
		return nil, err
	}
	pass, err := GetSecret("DB_PASSWORD")
	if err != nil {
		return nil, err
	}

	cfg := mysql.Config{
		User:                 user,
		Passwd:               pass,
		Net:                  "tcp",
		Addr:                 "mariadb:3306",
		DBName:               "bridge",
		ParseTime:            true,
		AllowNativePasswords: true,
	}

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("sql.Open: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("db ping: %w", err)
	}
	return db, nil
}
