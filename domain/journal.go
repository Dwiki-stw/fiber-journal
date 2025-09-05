package domain

import (
	"context"
	"fiber-journal/dto"
	"fiber-journal/model"
)

type JournalRepository interface {
	Create(ctx context.Context, journal *model.Journal) (*model.Journal, error)
	FindByID(ctx context.Context, id uint) (*model.Journal, error)
	FindByUser(ctx context.Context, userID uint) ([]model.Journal, error)
	Update(ctx context.Context, journal *model.Journal) error
	Delete(ctx context.Context, id uint) error
}

type JournalService interface {
	CreateJournal(ctx context.Context, req *dto.CreateJournalRequest, creatorID uint) (*dto.CreatedJournalResponse, error)
	FindJournalByID(ctx context.Context, id uint) (*dto.JournalResponse, error)
	FindJournalByUser(ctx context.Context, userID uint) ([]dto.MyJournalResponse, error)
	UpdateJournal(ctx context.Context, req *dto.UpdateJournalRequest, id uint, userId uint) error
	DeleteJournal(ctx context.Context, journalId uint, userId uint) error
}
