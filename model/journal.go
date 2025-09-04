package model

import (
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type Journal struct {
	gorm.Model
	Title           string
	Content         string
	Tags            pq.StringArray `gorm:"type:text[]"`
	Mood            string
	ReflectionScore int
	SelfTalk        string
	IsPrivate       bool

	CreatorID uint
	Creator   User `gorm:"foreignKey:CreatorID"`
}
