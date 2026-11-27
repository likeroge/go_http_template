package repos

import "database/sql"

type AppRepo struct {
	NotesRepo *NotesRepo
}

func NewAppRepo(db *sql.DB) *AppRepo {

	notes := NewNotesRepo(db)

	return &AppRepo{
		NotesRepo: notes,
	}

}
