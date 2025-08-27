package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	ID        int    `json:"id"`
	Nama      string `json:"nama"`
	Email     string `json:"email"`
	Pass      string `json:"pass"`
	CreatedAt string `json:"create_at"`
	UpdateAt  string `json:"update_at"`
}
