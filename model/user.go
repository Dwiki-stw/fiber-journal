package model

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name  string
	Email string
	Pass  string

	Journal []Journal `gorm:"foreignKey:CreatorID"`
}
