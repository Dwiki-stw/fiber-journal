package repository

import (
	"context"
	"fiber-journal/domain"
	"fiber-journal/model"
	"fmt"

	"gorm.io/gorm"
)

type journal struct {
	db *gorm.DB
}

func NewJournal(db *gorm.DB) domain.JournalRepository {
	return &journal{db: db}
}

func (j *journal) Create(ctx context.Context, journal *model.Journal) (*model.Journal, error) {
	err := j.db.WithContext(ctx).Create(journal).Error
	if err != nil {
		return nil, err
	}

	return journal, nil
}

func (j *journal) Delete(ctx context.Context, id uint) error {
	result := j.db.WithContext(ctx).Model(&model.Journal{}).Where("id = ?", id).Delete(&model.Journal{})

	if result.RowsAffected == 0 {
		return fmt.Errorf("no journal found with id %d", id)
	}

	return result.Error
}

func (j *journal) FindByID(ctx context.Context, id uint) (*model.Journal, error) {
	var journal model.Journal
	if err := j.db.WithContext(ctx).Preload("Creator").First(&journal, id).Error; err != nil {
		return nil, err
	}
	return &journal, nil
}

func (j *journal) FindByUser(ctx context.Context, userID uint) ([]model.Journal, error) {
	var journals []model.Journal
	if err := j.db.WithContext(ctx).Where("creator_id = ?", userID).Find(&journals).Error; err != nil {
		return nil, err
	}
	return journals, nil
}

func (j *journal) Update(ctx context.Context, journal *model.Journal) error {
	return j.db.WithContext(ctx).Model(&model.Journal{}).Where("id= ?", journal.ID).Updates(journal).Error
}
