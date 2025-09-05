package service

import (
	"context"
	"errors"
	"fiber-journal/domain"
	"fiber-journal/dto"
	"fiber-journal/model"

	"gorm.io/gorm"
)

type journalService struct {
	repo domain.JournalRepository
}

func NewJournalService(repo domain.JournalRepository) domain.JournalService {
	return &journalService{repo: repo}
}

func (j *journalService) CreateJournal(ctx context.Context, req *dto.CreateJournalRequest, creatorID uint) (*dto.CreatedJournalResponse, error) {
	journal := model.Journal{
		Title:           req.Title,
		Content:         req.Content,
		Tags:            req.Tags,
		Mood:            req.Mood,
		ReflectionScore: req.ReflectionScore,
		SelfTalk:        req.SelfTalk,
		IsPrivate:       req.IsPrivate,
		CreatorID:       creatorID,
	}

	created, err := j.repo.Create(ctx, &journal)
	if err != nil {
		return nil, err
	}

	return &dto.CreatedJournalResponse{
		ID:        created.ID,
		Title:     created.Title,
		CreatedAt: created.CreatedAt,
	}, nil
}

func (j *journalService) DeleteJournal(ctx context.Context, journalId uint, userId uint) error {
	jounal, err := j.repo.FindByID(ctx, journalId)
	if err != nil {
		return err
	}

	if jounal.CreatorID != userId {
		return errors.New("you not the owner of this journal")
	}

	return j.repo.Delete(ctx, journalId)
}

func (j *journalService) FindJournalByID(ctx context.Context, id uint) (*dto.JournalResponse, error) {

	journal, err := j.repo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New(err.Error())
	}

	return &dto.JournalResponse{
		ID:              journal.ID,
		Title:           journal.Title,
		Content:         journal.Content,
		Tags:            journal.Tags,
		Mood:            journal.Mood,
		RelfectionScore: journal.ReflectionScore,
		SelfTalk:        journal.SelfTalk,
		IsPrivate:       journal.IsPrivate,
		Creator: dto.Creator{
			ID:   journal.CreatorID,
			Name: journal.Creator.Name,
		},
		CreatedAt: journal.CreatedAt,
		UpdatedAt: journal.UpdatedAt,
	}, nil
}

func (j *journalService) FindJournalByUser(ctx context.Context, userID uint) ([]dto.MyJournalResponse, error) {
	var response []dto.MyJournalResponse
	journals, err := j.repo.FindByUser(ctx, userID)
	if err != nil {
		return nil, errors.New(err.Error())
	}

	if journals == nil {
		return []dto.MyJournalResponse{}, nil
	}

	for _, j := range journals {
		response = append(response, dto.MyJournalResponse{
			ID:              j.ID,
			Title:           j.Title,
			Content:         j.Content,
			Tags:            j.Tags,
			Mood:            j.Mood,
			SelfTalk:        j.SelfTalk,
			RelfectionScore: j.ReflectionScore,
			IsPrivate:       j.IsPrivate,
			CreatedAt:       j.CreatedAt,
			UpdatedAt:       j.UpdatedAt,
		})
	}

	return response, nil
}

func (j *journalService) UpdateJournal(ctx context.Context, req *dto.UpdateJournalRequest, id uint, userId uint) error {
	journal, err := j.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if journal.CreatorID != userId {
		return errors.New("you not the owner of this journal")
	}

	journalNew := model.Journal{
		Model:           gorm.Model{ID: id},
		Title:           req.Title,
		Content:         req.Content,
		Tags:            req.Tags,
		Mood:            req.Mood,
		ReflectionScore: req.ReflectionScore,
		SelfTalk:        req.SelfTalk,
		IsPrivate:       req.IsPrivate,
	}
	return j.repo.Update(ctx, &journalNew)
}
