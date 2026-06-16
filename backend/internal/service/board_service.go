package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"

	"github.com/whiteboard-app/backend/internal/models"
)

// --- Folder methods ---

func (s *Service) CreateFolder(ctx context.Context, userID string, req models.CreateFolderRequest) (*models.FolderDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	if !s.isWorkspaceEditorOrAbove(ctx, userID, req.WorkspaceID) {
		return nil, fmt.Errorf("editor access required")
	}

	folder := &models.Folder{
		ID:          uuid.New(),
		WorkspaceID: req.WorkspaceID,
		ParentID:    req.ParentID,
		Name:        req.Name,
		CreatedBy:   uid,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Folder.Create(ctx, folder); err != nil {
		return nil, fmt.Errorf("failed to create folder: %w", err)
	}

	return &models.FolderDTO{
		ID:          folder.ID,
		WorkspaceID: folder.WorkspaceID,
		ParentID:    folder.ParentID,
		Name:        folder.Name,
		CreatedBy:   folder.CreatedBy,
		CreatedAt:   folder.CreatedAt,
		UpdatedAt:   folder.UpdatedAt,
	}, nil
}

func (s *Service) ListFolders(ctx context.Context, userID, workspaceID string) ([]models.FolderDTO, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}

	if !s.isWorkspaceMember(ctx, userID, wsID) {
		return nil, fmt.Errorf("access denied")
	}

	folders, err := s.repo.Folder.ListByWorkspace(ctx, wsID)
	if err != nil {
		return nil, fmt.Errorf("failed to list folders: %w", err)
	}

	dtos := make([]models.FolderDTO, len(folders))
	for i, f := range folders {
		dtos[i] = models.FolderDTO{
			ID:          f.ID,
			WorkspaceID: f.WorkspaceID,
			ParentID:    f.ParentID,
			Name:        f.Name,
			CreatedBy:   f.CreatedBy,
			CreatedAt:   f.CreatedAt,
			UpdatedAt:   f.UpdatedAt,
		}
	}
	return dtos, nil
}

func (s *Service) UpdateFolder(ctx context.Context, userID, folderID string, req models.UpdateFolderRequest) (*models.FolderDTO, error) {
	fID, err := uuid.Parse(folderID)
	if err != nil {
		return nil, fmt.Errorf("invalid folder ID")
	}

	folder, err := s.repo.Folder.GetByID(ctx, fID)
	if err != nil {
		return nil, fmt.Errorf("folder not found")
	}

	if !s.isWorkspaceEditorOrAbove(ctx, userID, folder.WorkspaceID) {
		return nil, fmt.Errorf("editor access required")
	}

	if req.Name != nil {
		folder.Name = *req.Name
	}
	if req.ParentID != nil {
		folder.ParentID = req.ParentID
	}
	folder.UpdatedAt = time.Now()

	if err := s.repo.Folder.Update(ctx, folder); err != nil {
		return nil, fmt.Errorf("failed to update folder: %w", err)
	}

	return &models.FolderDTO{
		ID:          folder.ID,
		WorkspaceID: folder.WorkspaceID,
		ParentID:    folder.ParentID,
		Name:        folder.Name,
		CreatedBy:   folder.CreatedBy,
		CreatedAt:   folder.CreatedAt,
		UpdatedAt:   folder.UpdatedAt,
	}, nil
}

func (s *Service) DeleteFolder(ctx context.Context, userID, folderID string) error {
	fID, err := uuid.Parse(folderID)
	if err != nil {
		return fmt.Errorf("invalid folder ID")
	}

	folder, err := s.repo.Folder.GetByID(ctx, fID)
	if err != nil {
		return fmt.Errorf("folder not found")
	}

	if !s.isWorkspaceEditorOrAbove(ctx, userID, folder.WorkspaceID) {
		return fmt.Errorf("editor access required")
	}

	return s.repo.Folder.Delete(ctx, fID)
}

// --- Board methods ---

func (s *Service) CreateBoard(ctx context.Context, userID string, req models.CreateBoardRequest) (*models.BoardDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	if !s.isWorkspaceEditorOrAbove(ctx, userID, req.WorkspaceID) {
		return nil, fmt.Errorf("editor access required")
	}

	width := 1920
	if req.Width != nil {
		width = *req.Width
	}
	height := 1080
	if req.Height != nil {
		height = *req.Height
	}
	background := "#ffffff"
	if req.Background != nil {
		background = *req.Background
	}
	data := req.Data
	if data == nil {
		data = json.RawMessage(`{}`)
	}

	board := &models.Board{
		ID:          uuid.New(),
		WorkspaceID: req.WorkspaceID,
		FolderID:    req.FolderID,
		Title:       req.Title,
		Description: req.Description,
		Data:        data,
		Width:       width,
		Height:      height,
		Background:  background,
		IsPublic:    false,
		CreatedBy:   uid,
		UpdatedBy:   &uid,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Board.Create(ctx, board); err != nil {
		return nil, fmt.Errorf("failed to create board: %w", err)
	}

	return boardToDTO(board), nil
}

func (s *Service) GetBoard(ctx context.Context, userID, boardID string) (*models.BoardDetailDTO, error) {
	bID, err := uuid.Parse(boardID)
	if err != nil {
		return nil, fmt.Errorf("invalid board ID")
	}

	if !s.canAccessBoard(ctx, userID, bID) {
		return nil, fmt.Errorf("access denied")
	}

	board, err := s.repo.Board.GetByID(ctx, bID)
	if err != nil {
		return nil, fmt.Errorf("board not found")
	}

	return &models.BoardDetailDTO{
		BoardDTO: *boardToDTO(board),
		Data:     board.Data,
	}, nil
}

func (s *Service) ListBoards(ctx context.Context, userID, workspaceID string, folderID *string) ([]models.BoardDTO, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}

	if !s.isWorkspaceMember(ctx, userID, wsID) {
		return nil, fmt.Errorf("access denied")
	}

	boards, err := s.repo.Board.ListByWorkspace(ctx, wsID)
	if err != nil {
		return nil, fmt.Errorf("failed to list boards: %w", err)
	}

	dtos := make([]models.BoardDTO, 0, len(boards))
	for _, b := range boards {
		if folderID != nil {
			if b.FolderID == nil || b.FolderID.String() != *folderID {
				continue
			}
		} else {
			if b.FolderID != nil {
				continue
			}
		}
		dtos = append(dtos, *boardToDTO(b))
	}
	return dtos, nil
}

func (s *Service) UpdateBoard(ctx context.Context, userID, boardID string, req models.UpdateBoardRequest) (*models.BoardDTO, error) {
	bID, err := uuid.Parse(boardID)
	if err != nil {
		return nil, fmt.Errorf("invalid board ID")
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	board, err := s.repo.Board.GetByID(ctx, bID)
	if err != nil {
		return nil, fmt.Errorf("board not found")
	}

	if !s.isWorkspaceEditorOrAbove(ctx, userID, board.WorkspaceID) {
		return nil, fmt.Errorf("editor access required")
	}

	if req.Title != nil {
		board.Title = *req.Title
	}
	if req.Description != nil {
		board.Description = req.Description
	}
	if req.FolderID != nil {
		board.FolderID = req.FolderID
	}
	if req.Width != nil {
		board.Width = *req.Width
	}
	if req.Height != nil {
		board.Height = *req.Height
	}
	if req.Background != nil {
		board.Background = *req.Background
	}
	if req.IsPublic != nil {
		board.IsPublic = *req.IsPublic
	}
	if req.Data != nil {
		board.Data = req.Data
	}
	board.UpdatedBy = &uid
	board.UpdatedAt = time.Now()

	if err := s.repo.Board.Update(ctx, board); err != nil {
		return nil, fmt.Errorf("failed to update board: %w", err)
	}

	return boardToDTO(board), nil
}

func (s *Service) DeleteBoard(ctx context.Context, userID, boardID string) error {
	bID, err := uuid.Parse(boardID)
	if err != nil {
		return fmt.Errorf("invalid board ID")
	}

	board, err := s.repo.Board.GetByID(ctx, bID)
	if err != nil {
		return fmt.Errorf("board not found")
	}

	if !s.isWorkspaceAdmin(ctx, userID, board.WorkspaceID) && board.CreatedBy.String() != userID {
		return fmt.Errorf("admin or creator access required")
	}

	return s.repo.Board.Delete(ctx, bID)
}

func (s *Service) DuplicateBoard(ctx context.Context, userID, boardID string) (*models.BoardDTO, error) {
	bID, err := uuid.Parse(boardID)
	if err != nil {
		return nil, fmt.Errorf("invalid board ID")
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	board, err := s.repo.Board.GetByID(ctx, bID)
	if err != nil {
		return nil, fmt.Errorf("board not found")
	}

	if !s.isWorkspaceEditorOrAbove(ctx, userID, board.WorkspaceID) {
		return nil, fmt.Errorf("editor access required")
	}

	newBoard := &models.Board{
		ID:          uuid.New(),
		WorkspaceID: board.WorkspaceID,
		FolderID:    board.FolderID,
		Title:       board.Title + " (copy)",
		Description: board.Description,
		Data:        board.Data,
		Width:       board.Width,
		Height:      board.Height,
		Background:  board.Background,
		IsPublic:    false,
		CreatedBy:   uid,
		UpdatedBy:   &uid,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Board.Create(ctx, newBoard); err != nil {
		return nil, fmt.Errorf("failed to duplicate board: %w", err)
	}

	return boardToDTO(newBoard), nil
}

func (s *Service) GetBoardPermissions(ctx context.Context, userID, boardID string) ([]models.BoardPermissionDTO, error) {
	bID, err := uuid.Parse(boardID)
	if err != nil {
		return nil, fmt.Errorf("invalid board ID")
	}

	board, err := s.repo.Board.GetByID(ctx, bID)
	if err != nil {
		return nil, fmt.Errorf("board not found")
	}

	if !s.isWorkspaceAdmin(ctx, userID, board.WorkspaceID) {
		return nil, fmt.Errorf("admin access required")
	}

	perms, err := s.repo.BoardPermission.ListByBoard(ctx, bID)
	if err != nil {
		return nil, fmt.Errorf("failed to list permissions: %w", err)
	}

	dtos := make([]models.BoardPermissionDTO, len(perms))
	for i, p := range perms {
		dto := models.BoardPermissionDTO{
			ID:        p.ID,
			BoardID:   p.BoardID,
			UserID:    p.UserID,
			RoleID:    p.RoleID,
			GrantedBy: p.GrantedBy,
			GrantedAt: p.GrantedAt,
		}
		if p.User != nil {
			dto.UserName = p.User.Email
		}
		if p.Role != nil {
			dto.RoleName = p.Role.Name
		}
		dtos[i] = dto
	}
	return dtos, nil
}

func (s *Service) SetBoardPermission(ctx context.Context, userID, boardID string, req models.GrantBoardPermissionRequest) error {
	bID, err := uuid.Parse(boardID)
	if err != nil {
		return fmt.Errorf("invalid board ID")
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID")
	}

	board, err := s.repo.Board.GetByID(ctx, bID)
	if err != nil {
		return fmt.Errorf("board not found")
	}

	if !s.isWorkspaceAdmin(ctx, userID, board.WorkspaceID) {
		return fmt.Errorf("admin access required")
	}

	perm := &models.BoardPermission{
		ID:        uuid.New(),
		BoardID:   bID,
		UserID:    req.UserID,
		RoleID:    req.RoleID,
		GrantedBy: uid,
		GrantedAt: time.Now(),
	}
	return s.repo.BoardPermission.Set(ctx, perm)
}

// --- Board History methods ---

func (s *Service) RecordChange(ctx context.Context, boardID, userID string, operation json.RawMessage, revision int64) error {
	bID, err := uuid.Parse(boardID)
	if err != nil {
		return fmt.Errorf("invalid board ID")
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID")
	}

	history := &models.BoardHistory{
		ID:        uuid.New(),
		BoardID:   bID,
		UserID:    uid,
		Action:    fmt.Sprintf("patch@%d", revision),
		Snapshot:  operation,
		CreatedAt: time.Now(),
	}
	return s.repo.BoardHistory.Create(ctx, history)
}

func (s *Service) GetBoardHistory(ctx context.Context, boardID string, limit, offset int) ([]models.BoardHistoryDTO, error) {
	bID, err := uuid.Parse(boardID)
	if err != nil {
		return nil, fmt.Errorf("invalid board ID")
	}

	items, err := s.repo.BoardHistory.ListByBoard(ctx, bID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get history: %w", err)
	}

	dtos := make([]models.BoardHistoryDTO, len(items))
	for i, h := range items {
		dto := models.BoardHistoryDTO{
			ID:        h.ID,
			BoardID:   h.BoardID,
			UserID:    h.UserID,
			Action:    h.Action,
			Snapshot:  h.Snapshot,
			CreatedAt: h.CreatedAt,
		}
		if h.User != nil {
			if h.User.DisplayName != nil {
				dto.UserName = *h.User.DisplayName
			} else {
				dto.UserName = h.User.Email
			}
		}
		dtos[i] = dto
	}
	return dtos, nil
}

func (s *Service) GetBoardRevision(ctx context.Context, boardID string, revision int64) (*models.BoardHistoryDTO, error) {
	bID, err := uuid.Parse(boardID)
	if err != nil {
		return nil, fmt.Errorf("invalid board ID")
	}

	h, err := s.repo.BoardHistory.GetByBoardAndRevision(ctx, bID, int(revision))
	if err != nil {
		return nil, fmt.Errorf("revision not found")
	}

	dto := &models.BoardHistoryDTO{
		ID:        h.ID,
		BoardID:   h.BoardID,
		UserID:    h.UserID,
		Action:    h.Action,
		Snapshot:  h.Snapshot,
		CreatedAt: h.CreatedAt,
	}
	if h.User != nil {
		if h.User.DisplayName != nil {
			dto.UserName = *h.User.DisplayName
		} else {
			dto.UserName = h.User.Email
		}
	}
	return dto, nil
}

func (s *Service) RestoreRevision(ctx context.Context, boardID, userID string, revision int64) error {
	bID, err := uuid.Parse(boardID)
	if err != nil {
		return fmt.Errorf("invalid board ID")
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID")
	}

	board, err := s.repo.Board.GetByID(ctx, bID)
	if err != nil {
		return fmt.Errorf("board not found")
	}

	if !s.isWorkspaceEditorOrAbove(ctx, userID, board.WorkspaceID) {
		return fmt.Errorf("editor access required")
	}

	h, err := s.repo.BoardHistory.GetByBoardAndRevision(ctx, bID, int(revision))
	if err != nil {
		return fmt.Errorf("revision not found")
	}

	// Record restore operation
	restoreOp, _ := json.Marshal(map[string]interface{}{
		"type":         "restore",
		"fromRevision": revision,
	})
	s.RecordChange(ctx, boardID, userID, restoreOp, 0)

	// Apply the historical operation as the new snapshot
	board.Data = h.Snapshot
	board.UpdatedBy = &uid
	board.UpdatedAt = time.Now()
	return s.repo.Board.Update(ctx, board)
}

// --- Asset methods ---

func (s *Service) UploadAsset(ctx context.Context, file io.Reader, filename, contentType string, size int64) (string, error) {
	assetID := uuid.New().String()
	bucket := s.cfg.S3Bucket

	err := s.minioClient.PutObject(ctx, bucket, assetID+"/"+filename, file, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload asset: %w", err)
	}

	return assetID + "/" + filename, nil
}

func (s *Service) DeleteAsset(ctx context.Context, assetID string) error {
	bucket := s.cfg.S3Bucket
	return s.minioClient.RemoveObject(ctx, bucket, assetID, minio.RemoveObjectOptions{})
}

// --- Helper ---

func boardToDTO(b *models.Board) *models.BoardDTO {
	return &models.BoardDTO{
		ID:           b.ID,
		WorkspaceID:  b.WorkspaceID,
		FolderID:     b.FolderID,
		Title:        b.Title,
		Description:  b.Description,
		ThumbnailURL: b.ThumbnailURL,
		Width:        b.Width,
		Height:       b.Height,
		Background:   b.Background,
		IsPublic:     b.IsPublic,
		CreatedBy:    b.CreatedBy,
		UpdatedBy:    b.UpdatedBy,
		CreatedAt:    b.CreatedAt,
		UpdatedAt:    b.UpdatedAt,
	}
}
