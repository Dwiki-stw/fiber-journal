package dto

import "time"

type CreateJournalRequest struct {
	Title           string   `json:"title" validate:"required, min=3"`
	Content         string   `json:"content" validate:"required"`
	Tags            []string `json:"tags"`
	Mood            string   `json:"mood" validate:"omitempty, oneof=haapy sad neutral frustrated anxious"`
	ReflectionScore int      `json:"reflection_score"  validate:"omitempty, min=0, max=10"`
	SelfTalk        string   `json:"self_talk"`
	IsPrivate       bool     `json:"is_private"`
}

type UpdateJournalRequest struct {
	Title           string   `json:"title" validate:"required, min=3"`
	Content         string   `json:"content" validate:"required"`
	Tags            []string `json:"tags"`
	Mood            string   `json:"mood" validate:"omitempty, oneof=haapy sad neutral frustrated anxious"`
	ReflectionScore int      `json:"reflection_score"  validate:"omitempty, min=0, max=10"`
	SelfTalk        string   `json:"self_talk"`
	IsPrivate       bool     `json:"is_private"`
}

type Creator struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type JournalResponse struct {
	ID              uint      `json:"id"`
	Title           string    `json:"title"`
	Content         string    `json:"content"`
	Tags            []string  `json:"tags"`
	Mood            string    `json:"mood"`
	RelfectionScore int       `json:"reflection_score"`
	SelfTalk        string    `json:"self_talk"`
	IsPrivate       bool      `json:"is_private"`
	Creator         Creator   `json:"creator"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type MyJournalResponse struct {
	ID              uint      `json:"id"`
	Title           string    `json:"title"`
	Content         string    `json:"content"`
	Tags            []string  `json:"tags"`
	Mood            string    `json:"mood"`
	RelfectionScore int       `json:"reflection_score"`
	SelfTalk        string    `json:"self_talk"`
	IsPrivate       bool      `json:"is_private"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CreatedJournalResponse struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}
