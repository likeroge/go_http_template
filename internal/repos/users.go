package repos

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/likeroge/hello/internal/models"
)

type UsersRepo struct {
	db *sql.DB
}

func NewUsersRepo(db *sql.DB) *UsersRepo {
	return &UsersRepo{
		db: db,
	}
}

func (repo *UsersRepo) Create(dto *models.CreateUser) (int64, error) {
	result, err := repo.db.Exec("INSERT INTO users (name, email) VALUES (?, ?)", dto.Name, dto.Email)
	if err != nil {
		return -1, fmt.Errorf("Create user - repo.db.Exec %w", err)
	}
	return result.LastInsertId()
}

func (repo *UsersRepo) Delete(id int64) (int64, error) {
	result, err := repo.db.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return 0, err
	}
	affectedRows, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if affectedRows == 0 {
		return -1, ErrUserNotFound
	}
	return id, nil
}

func (repo *UsersRepo) GetAll() ([]*models.User, error) {
	rows, err := repo.db.Query("SELECT * FROM users")
	if err != nil {
		return nil, fmt.Errorf("GetAll users - repo.db.Query %w", err)
	}
	defer rows.Close()
	var users = make([]*models.User, 0)

	for rows.Next() {
		entity := &models.User{}
		err := rows.Scan(&entity.ID, &entity.Name, &entity.Email, &entity.Created)
		if err != nil {
			return nil, fmt.Errorf("GetAll notes - rows.Scan %w", err)
		}
		users = append(users, entity)
	}
	return users, rows.Err()

}

var ErrUserNotFound = errors.New("User not found")

func (repo *UsersRepo) GetUserByID(id int64) (*models.User, error) {
	row := repo.db.QueryRow("SELECT * FROM users WHERE id = ?", id)

	if row == nil {
		return nil, ErrUserNotFound
	}
	var entity *models.User = &models.User{}
	err := row.Scan(&entity.ID, &entity.Name, &entity.Email, &entity.Created)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return entity, nil
}
