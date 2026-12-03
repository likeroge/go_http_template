package repos

import (
	"database/sql"
	"fmt"

	"github.com/likeroge/hello/internal/models"
)

type CommentsRepo struct {
	db *sql.DB
}

func NewCommentsRepo(db *sql.DB) *CommentsRepo {
	return &CommentsRepo{
		db: db,
	}
}

func (repo *CommentsRepo) Create(dto *models.CreateComment) (int64, error) {
	result, err := repo.db.Exec("INSERT INTO comments (text, note_id, user_id) VALUES (?, ?)", dto.Text, dto.NoteId, dto.UserId)
	if err != nil {
		return -1, fmt.Errorf("Create comments - repo.db.Exec %w", err)
	}
	return result.LastInsertId()
}

func (repo *CommentsRepo) GetAll() ([]*models.Comment, error) {
	rows, err := repo.db.Query("SELECT * FROM comments")
	if err != nil {
		return nil, fmt.Errorf("GetAll comments - repo.db.Query %w", err)
	}
	defer rows.Close()
	var entities = make([]*models.Comment, 0)

	for rows.Next() {
		entity := &models.Comment{}
		err := rows.Scan(&entity.ID, &entity.NoteId, &entity.UserId, &entity.Text, &entity.Created)
		if err != nil {
			return nil, fmt.Errorf("GetAll comments - rows.Scan %w", err)
		}
		entities = append(entities, entity)
	}
	return entities, rows.Err()

}
