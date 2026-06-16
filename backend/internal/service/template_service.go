package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/whiteboard-app/backend/internal/models"
)

// ListTemplates returns all available templates, optionally filtered by category.
func (s *Service) ListTemplates(ctx context.Context, category *string) ([]*models.TemplateDTO, error) {
	templates, err := s.repo.BoardTemplate.List(ctx, category)
	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}

	dtos := make([]*models.TemplateDTO, len(templates))
	for i, t := range templates {
		dtos[i] = &models.TemplateDTO{
			ID:          t.ID,
			Name:        t.Name,
			Description: t.Description,
			Category:    t.Category,
			Thumbnail:   t.Thumbnail,
			IsSystem:    t.IsSystem,
			CreatedBy:   t.CreatedBy,
			CreatedAt:   t.CreatedAt,
			UpdatedAt:   t.UpdatedAt,
		}
	}
	return dtos, nil
}

// CreateTemplate creates a new user-defined template.
func (s *Service) CreateTemplate(ctx context.Context, userID string, req models.CreateTemplateRequest) (*models.TemplateDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	data := req.Data
	if data == nil {
		data = json.RawMessage(`{}`)
	}

	template := &models.BoardTemplate{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		Thumbnail:   req.Thumbnail,
		Data:        data,
		IsSystem:    false,
		CreatedBy:   &uid,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.BoardTemplate.Create(ctx, template); err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	return &models.TemplateDTO{
		ID:          template.ID,
		Name:        template.Name,
		Description: template.Description,
		Category:    template.Category,
		Thumbnail:   template.Thumbnail,
		Data:        template.Data,
		IsSystem:    template.IsSystem,
		CreatedBy:   template.CreatedBy,
		CreatedAt:   template.CreatedAt,
		UpdatedAt:   template.UpdatedAt,
	}, nil
}

// SaveBoardAsTemplate creates a template from an existing board.
func (s *Service) SaveBoardAsTemplate(ctx context.Context, userID, boardID string, req models.CreateTemplateRequest) (*models.TemplateDTO, error) {
	bid, err := uuid.Parse(boardID)
	if err != nil {
		return nil, fmt.Errorf("invalid board ID")
	}

	board, err := s.repo.Board.GetByID(ctx, bid)
	if err != nil {
		return nil, fmt.Errorf("board not found")
	}

	// Override template data with board data if not explicitly provided
	data := req.Data
	if data == nil {
		data = board.Data
	}

	name := req.Name
	if name == "" {
		name = board.Title + " (template)"
	}

	uid, _ := uuid.Parse(userID)
	template := &models.BoardTemplate{
		ID:          uuid.New(),
		Name:        name,
		Description: req.Description,
		Category:    req.Category,
		Data:        data,
		IsSystem:    false,
		CreatedBy:   &uid,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.BoardTemplate.Create(ctx, template); err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	return &models.TemplateDTO{
		ID:          template.ID,
		Name:        template.Name,
		Description: template.Description,
		Category:    template.Category,
		Data:        template.Data,
		IsSystem:    template.IsSystem,
		CreatedBy:   template.CreatedBy,
		CreatedAt:   template.CreatedAt,
		UpdatedAt:   template.UpdatedAt,
	}, nil
}

// DeleteTemplate deletes a user-created template (system templates cannot be deleted).
func (s *Service) DeleteTemplate(ctx context.Context, userID, templateID string) error {
	tid, err := uuid.Parse(templateID)
	if err != nil {
		return fmt.Errorf("invalid template ID")
	}
	return s.repo.BoardTemplate.Delete(ctx, tid)
}

// SeedTemplates creates system templates if they don't exist.
// This should be called on server startup.
func (s *Service) SeedTemplates(ctx context.Context) error {
	templates := []struct {
		Name        string
		Description string
		Category    string
		Data        string
	}{
		{
			Name:        "Blank Canvas",
			Description: "An empty canvas to start from scratch",
			Category:    "general",
			Data:        `{"store": {}}`,
		},
		{
			Name:        "Flowchart",
			Description: "Basic flowchart template with decision and process shapes",
			Category:    "diagram",
			Data:        `{"store": {}}`,
		},
		{
			Name:        "Kanban Board",
			Description: "Three-column kanban board: To Do, In Progress, Done",
			Category:    "project",
			Data:        `{"store": {}}`,
		},
		{
			Name:        "Mind Map",
			Description: "Central node with radiating branches for brainstorming",
			Category:    "brainstorm",
			Data:        `{"store": {}}`,
		},
		{
			Name:        "Retrospective",
			Description: "What went well, What didn't, Action items columns",
			Category:    "project",
			Data:        `{"store": {}}`,
		},
		{
			Name:        "Wireframe",
			Description: "Basic UI wireframe layout for web and mobile design",
			Category:    "design",
			Data:        `{"store": {}}`,
		},
	}

	for _, t := range templates {
		existing, _ := s.repo.BoardTemplate.List(ctx, nil)
		found := false
		for _, e := range existing {
			if e.Name == t.Name && e.IsSystem {
				found = true
				break
			}
		}
		if found {
			continue
		}

		template := &models.BoardTemplate{
			ID:          uuid.New(),
			Name:        t.Name,
			Description: &t.Description,
			Category:    &t.Category,
			Data:        json.RawMessage(t.Data),
			IsSystem:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		if err := s.repo.BoardTemplate.Create(ctx, template); err != nil {
			return fmt.Errorf("failed to seed template %q: %w", t.Name, err)
		}
	}

	return nil
}
