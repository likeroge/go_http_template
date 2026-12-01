package repos

import (
	"database/sql"
	"errors"
	"strconv"

	"github.com/likeroge/hello/internal/models"
	"github.com/likeroge/hello/internal/utils"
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
		return -1, err
	}
	return result.LastInsertId()
}

func (repo *NotesRepo) Delete(id int64) (int64, error) {

	// if errors.Is(n.Err(), sql.ErrNoRows) {
	// 	return -1, n.Err()
	// }
	result, err := repo.db.Exec("DELETE FROM notes WHERE id = ?", id)
	if err != nil {
		return -1, err
	}
	affectedRows, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if affectedRows == 0 {
		// return -1, errors.New("Note with id: " + strconv.Itoa(int(id)) + " not found"
		return -1, utils.ErrNotFound
	}
	return id, nil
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
		err := rows.Scan(&note.ID, &note.Title, &note.Body, &note.Created)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	return notes, rows.Err()
}

func (repo *NotesRepo) GetNoteByID(id int64) (*models.Note, error) {
	row := repo.db.QueryRow("SELECT * FROM notes WHERE id = ?", id)
	if row == nil {
		return nil, errors.New("Note with ID: " + strconv.Itoa(int(id)) + " not found")
	}
	var n *models.Note = &models.Note{}
	err := row.Scan(&n.ID, &n.Title, &n.Body, &n.Created)
	if err != nil {
		return nil, err
	}
	return n, nil
}
