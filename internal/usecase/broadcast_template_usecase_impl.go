package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
)

type broadcastTemplateUsecase struct {
	templateRepo repository.BroadcastTemplateRepository
}

func NewBroadcastTemplateUsecase(templateRepo repository.BroadcastTemplateRepository) usecase.BroadcastTemplateUsecase {
	return &broadcastTemplateUsecase{templateRepo: templateRepo}
}

func (u *broadcastTemplateUsecase) CreateTemplate(ctx context.Context, userID int64, req *usecase.CreateTemplateRequest) (*entity.BroadcastTemplate, error) {
	template := &entity.BroadcastTemplate{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		HTMLContent: req.HTMLContent,
		CreatedBy:   userID,
	}

	if err := u.templateRepo.Create(ctx, template); err != nil {
		return nil, err
	}

	return template, nil
}

func (u *broadcastTemplateUsecase) GetTemplate(ctx context.Context, id uuid.UUID) (*entity.BroadcastTemplate, error) {
	return u.templateRepo.GetByID(ctx, id)
}

func (u *broadcastTemplateUsecase) ListTemplates(ctx context.Context, limit, page int) ([]entity.BroadcastTemplate, int64, error) {
	offset := (page - 1) * limit
	return u.templateRepo.List(ctx, limit, offset)
}

func (u *broadcastTemplateUsecase) UpdateTemplate(ctx context.Context, id uuid.UUID, req *usecase.UpdateTemplateRequest) (*entity.BroadcastTemplate, error) {
	template, err := u.templateRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if template == nil {
		return nil, nil
	}

	template.Name = req.Name
	template.Description = req.Description
	template.HTMLContent = req.HTMLContent
	template.UpdatedAt = time.Now()

	if err := u.templateRepo.Update(ctx, template); err != nil {
		return nil, err
	}

	return template, nil
}

func (u *broadcastTemplateUsecase) DeleteTemplate(ctx context.Context, id uuid.UUID) error {
	return u.templateRepo.Delete(ctx, id)
}
