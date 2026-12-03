package repos

import "database/sql"

type AppRepo struct {
	NotesRepo     *NotesRepo
	UsersRepo     *UsersRepo
	CommentsRepos *CommentsRepo
}

func NewAppRepo(db *sql.DB) *AppRepo {

	notes := NewNotesRepo(db)
	users := NewUsersRepo(db)
	comments := NewCommentsRepo(db)

	return &AppRepo{
		NotesRepo:     notes,
		UsersRepo:     users,
		CommentsRepos: comments,
	}

}
