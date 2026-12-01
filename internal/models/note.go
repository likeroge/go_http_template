package models

type Note struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Body    string `json:"text"`
	Created string `json:"created"`
}

func NewNote() *Note {
	return &Note{}
}

type CreateNote struct {
	Text  string `json:"text"`
	Title string `json:"title"`
}
