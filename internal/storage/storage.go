package storage

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type Storage struct {
	Db *sql.DB
}

func Open(path string) (*Storage, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	migrate(db)
	const schema = `
			CREATE TABLE IF NOT EXISTS notes (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				title TEXT NOT NULL,
				body TEXT NOT NULL,
				created TEXT NOT NULL DEFAULT (datetime('now'))
			);`
	if result, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	} else {
		fmt.Printf("result: %v\n", result)
	}
	return &Storage{Db: db}, nil
}

func (s *Storage) Close() error {
	return s.Db.Close()
}
