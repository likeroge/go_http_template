package repos

import (
	"database/sql"
	"errors"
	"fmt"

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

func (repo *NotesRepo) Create(dto *models.CreateNote) (int64, error) {
	result, err := repo.db.Exec("INSERT INTO notes (title, body) VALUES (?, ?)", dto.Title, dto.Text)
	if err != nil {
		return -1, fmt.Errorf("Create note - repo.db.Exec %w", err)
	}
	return result.LastInsertId()
}

func (repo *NotesRepo) Delete(id int64) (int64, error) {
	result, err := repo.db.Exec("DELETE FROM notes WHERE id = ?", id)
	if err != nil {
		return 0, err
	}
	affectedRows, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if affectedRows == 0 {
		// return -1, errors.New("Note with id: " + strconv.Itoa(int(id)) + " not found"
		return -1, ErrNoteNotFound
	}
	return id, nil
}

func (repo *NotesRepo) GetAll() ([]*models.Note, error) {
	rows, err := repo.db.Query("SELECT * FROM notes")
	if err != nil {
		return nil, fmt.Errorf("GetAll notes - repo.db.Query %w", err)
	}
	defer rows.Close()
	var notes = make([]*models.Note, 0)

	for rows.Next() {
		note := &models.Note{}
		err := rows.Scan(&note.ID, &note.Title, &note.Body, &note.Created)
		if err != nil {
			return nil, fmt.Errorf("GetAll notes - rows.Scan %w", err)
		}
		notes = append(notes, note)
	}
	return notes, rows.Err()

}

var ErrNoteNotFound = errors.New("Note not found")

func (repo *NotesRepo) GetNoteByID(id int64) (*models.Note, error) {
	row := repo.db.QueryRow("SELECT * FROM notes WHERE id = ?", id)

	if row == nil {
		return nil, ErrNoteNotFound
	}
	var n *models.Note = &models.Note{}
	err := row.Scan(&n.ID, &n.Title, &n.Body, &n.Created)
	if err != nil {
		return nil, ErrNoteNotFound
	}
	return n, nil
}
