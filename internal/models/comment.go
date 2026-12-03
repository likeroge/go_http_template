package models

type Comment struct {
	ID      int    `json:"id"`
	Text    string `json:"text"`
	NoteId  int    `json:"note_id"`
	UserId  int    `json:"user_id"`
	Created string `json:"created"`
}

type CreateComment struct {
	Text   string `json:"text"`
	NoteId int    `json:"note_id"`
	UserId int    `json:"user_id"`
}
