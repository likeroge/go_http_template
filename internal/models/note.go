package models

type Note struct {
	Id      int    `json:"id"`
	Text    string `json:"text"`
	Title   string `json:"title"`
	Created string `json:"created"`
}

func NewNote() *Note {
	return &Note{}
}
