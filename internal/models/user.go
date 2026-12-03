package models

type User struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Created string `json:"created"`
}

type CreateUser struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}
