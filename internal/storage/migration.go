package storage

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"sort"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func migrate(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
        version INTEGER PRIMARY KEY,
        name TEXT NOT NULL,
        applied_at TEXT NOT NULL DEFAULT (datetime('now'))
    )`)
	if err != nil {
		return err
	}

	applied := map[int]bool{}
	rows, _ := db.Query(`SELECT version FROM schema_migrations`)
	for rows.Next() {
		var v int
		rows.Scan(&v)
		log.Println(v)
		applied[v] = true
	}
	rows.Close()

	entries, _ := migrationsFS.ReadDir("migrations")
	// сортировка по имени (0001_..., 0002_...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })

	for _, e := range entries {
		var version int
		log.Println(e.Name())
		fmt.Sscanf(e.Name(), "%04d", &version)
		if applied[version] {
			continue
		}

		content, _ := migrationsFS.ReadFile("migrations/" + e.Name())
		tx, _ := db.Begin()
		if _, err := tx.Exec(string(content)); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %s: %w", e.Name(), err)
		}
		tx.Exec(`INSERT INTO schema_migrations (version, name) VALUES (?, ?)`, version, e.Name())
		tx.Commit()
		log.Println("Migration " + e.Name() + " resolved")
	}
	return rows.Err()
}
