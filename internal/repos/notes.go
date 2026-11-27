package repos

import (
	"database/sql"

	"github.com/likeroge/hello/internal/models"
)

type NotesRepo struct {
	db *sql.DB
}

func NewNotesRepo(db *sql.DB) *NotesRepo {
	return &NotesRepo{
		db: db,
	}
}

func (repo *NotesRepo) GetAll() ([]*models.Note, error) {
	rows, err := repo.db.Query("SELECT * FROM notes")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var notes = make([]*models.Note, 0)

	for rows.Next() {
		note := &models.Note{}
		err := rows.Scan(&note.Id, &note.Title, &note.Text)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	return notes, nil
}
