package service

import (
	"context"
	"fmt"
	"net/smtp"
	"time"

	"github.com/google/uuid"

	"github.com/whiteboard-app/backend/internal/auth"
	"github.com/whiteboard-app/backend/internal/models"
)

// GetMe returns current user profile
func (s *Service) GetMe(ctx context.Context, userID string) (*models.UserDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	user, err := s.repo.User.GetByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	dto := &models.UserDTO{
		ID:          user.ID,
		Email:       user.Email,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarURL:   user.AvatarURL,
		IsActive:    user.IsActive,
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
	}
	if user.Role != nil {
		dto.Role = user.Role.Name
	}
	return dto, nil
}

// UpdateMe updates current user profile
func (s *Service) UpdateMe(ctx context.Context, userID string, req models.UpdateProfileRequest) (*models.UserDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	user, err := s.repo.User.GetByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	if req.DisplayName != nil {
		user.DisplayName = req.DisplayName
	}
	if req.AvatarURL != nil {
		user.AvatarURL = req.AvatarURL
	}
	user.UpdatedAt = time.Now()

	if err := s.repo.User.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	dto := &models.UserDTO{
		ID:          user.ID,
		Email:       user.Email,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarURL:   user.AvatarURL,
		IsActive:    user.IsActive,
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
	}
	if user.Role != nil {
		dto.Role = user.Role.Name
	}
	return dto, nil
}

// ChangePassword changes user password
func (s *Service) ChangePassword(ctx context.Context, userID string, req models.ChangePasswordRequest) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID")
	}

	user, err := s.repo.User.GetByID(ctx, uid)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	if user.LDAPDN != nil && *user.LDAPDN != "" {
		return fmt.Errorf("password change not available for LDAP users")
	}

	if user.PasswordHash == nil || !auth.CheckPassword(req.OldPassword, *user.PasswordHash) {
		return fmt.Errorf("incorrect current password")
	}

	hashedPw, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	user.PasswordHash = &hashedPw
	user.UpdatedAt = time.Now()
	return s.repo.User.Update(ctx, user)
}

// CreateWorkspace creates a new workspace
func (s *Service) CreateWorkspace(ctx context.Context, userID string, req models.CreateWorkspaceRequest) (*models.WorkspaceDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	ws := &models.Workspace{
		ID:        uuid.New(),
		Name:      req.Name,
		OwnerID:   uid,
		IsDefault: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if req.Description != nil {
		ws.Description = req.Description
	}

	if err := s.repo.Workspace.Create(ctx, ws); err != nil {
		return nil, fmt.Errorf("failed to create workspace: %w", err)
	}

	// Add creator as admin
	adminRoleID, roleErr := getOrCreateDefaultRoleID(ctx, s.repo, "admin")
	if roleErr != nil {
		return nil, fmt.Errorf("failed to resolve admin role: %w", roleErr)
	}

	member := &models.WorkspaceMember{
		ID:          uuid.New(),
		WorkspaceID: ws.ID,
		UserID:      uid,
		RoleID:      adminRoleID,
		JoinedAt:    time.Now(),
	}
	if err := s.repo.WorkspaceMember.Add(ctx, member); err != nil {
		return nil, fmt.Errorf("failed to add workspace member: %w", err)
	}

	return &models.WorkspaceDTO{
		ID:          ws.ID,
		Name:        ws.Name,
		Description: ws.Description,
		OwnerID:     ws.OwnerID,
		IsDefault:   ws.IsDefault,
		CreatedAt:   ws.CreatedAt,
		UpdatedAt:   ws.UpdatedAt,
	}, nil
}

// GetWorkspace returns workspace details
func (s *Service) GetWorkspace(ctx context.Context, userID, workspaceID string) (*models.WorkspaceDTO, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}

	if !s.isWorkspaceMember(ctx, userID, wsID) {
		return nil, fmt.Errorf("access denied")
	}

	ws, err := s.repo.Workspace.GetByID(ctx, wsID)
	if err != nil {
		return nil, fmt.Errorf("workspace not found")
	}

	return &models.WorkspaceDTO{
		ID:          ws.ID,
		Name:        ws.Name,
		Description: ws.Description,
		OwnerID:     ws.OwnerID,
		IsDefault:   ws.IsDefault,
		CreatedAt:   ws.CreatedAt,
		UpdatedAt:   ws.UpdatedAt,
	}, nil
}

// ListWorkspaces returns all workspaces for a user
func (s *Service) ListWorkspaces(ctx context.Context, userID string) ([]models.WorkspaceDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	workspaces, err := s.repo.Workspace.ListByUserID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to list workspaces: %w", err)
	}

	dtos := make([]models.WorkspaceDTO, len(workspaces))
	for i, ws := range workspaces {
		dtos[i] = models.WorkspaceDTO{
			ID:          ws.ID,
			Name:        ws.Name,
			Description: ws.Description,
			OwnerID:     ws.OwnerID,
			IsDefault:   ws.IsDefault,
			CreatedAt:   ws.CreatedAt,
			UpdatedAt:   ws.UpdatedAt,
		}
	}
	return dtos, nil
}

// UpdateWorkspace updates workspace (admin only)
func (s *Service) UpdateWorkspace(ctx context.Context, userID, workspaceID string, req models.UpdateWorkspaceRequest) (*models.WorkspaceDTO, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}

	if !s.isWorkspaceAdmin(ctx, userID, wsID) {
		return nil, fmt.Errorf("admin access required")
	}

	ws, err := s.repo.Workspace.GetByID(ctx, wsID)
	if err != nil {
		return nil, fmt.Errorf("workspace not found")
	}

	if req.Name != nil {
		ws.Name = *req.Name
	}
	if req.Description != nil {
		ws.Description = req.Description
	}
	ws.UpdatedAt = time.Now()

	if err := s.repo.Workspace.Update(ctx, ws); err != nil {
		return nil, fmt.Errorf("failed to update workspace: %w", err)
	}

	return &models.WorkspaceDTO{
		ID:          ws.ID,
		Name:        ws.Name,
		Description: ws.Description,
		OwnerID:     ws.OwnerID,
		IsDefault:   ws.IsDefault,
		CreatedAt:   ws.CreatedAt,
		UpdatedAt:   ws.UpdatedAt,
	}, nil
}

// DeleteWorkspace deletes workspace (admin only)
func (s *Service) DeleteWorkspace(ctx context.Context, userID, workspaceID string) error {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return fmt.Errorf("invalid workspace ID")
	}

	if !s.isWorkspaceAdmin(ctx, userID, wsID) {
		return fmt.Errorf("admin access required")
	}
	return s.repo.Workspace.Delete(ctx, wsID)
}

// AddWorkspaceMember adds a user to workspace (admin only)
func (s *Service) AddWorkspaceMember(ctx context.Context, userID, workspaceID string, req models.AddWorkspaceMemberRequest) error {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return fmt.Errorf("invalid workspace ID")
	}

	if !s.isWorkspaceAdmin(ctx, userID, wsID) {
		return fmt.Errorf("admin access required")
	}

	member := &models.WorkspaceMember{
		ID:          uuid.New(),
		WorkspaceID: wsID,
		UserID:      req.UserID,
		RoleID:      req.RoleID,
		JoinedAt:    time.Now(),
	}
	return s.repo.WorkspaceMember.Add(ctx, member)
}

// RemoveWorkspaceMember removes a user from workspace (admin only)
func (s *Service) RemoveWorkspaceMember(ctx context.Context, userID, workspaceID, memberUserID string) error {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return fmt.Errorf("invalid workspace ID")
	}
	mUID, err := uuid.Parse(memberUserID)
	if err != nil {
		return fmt.Errorf("invalid member user ID")
	}

	if !s.isWorkspaceAdmin(ctx, userID, wsID) {
		return fmt.Errorf("admin access required")
	}
	return s.repo.WorkspaceMember.Remove(ctx, wsID, mUID)
}

// UpdateMemberRole changes a member's role (admin only)
func (s *Service) UpdateMemberRole(ctx context.Context, userID, workspaceID, memberUserID string, roleID int) error {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return fmt.Errorf("invalid workspace ID")
	}
	mUID, err := uuid.Parse(memberUserID)
	if err != nil {
		return fmt.Errorf("invalid member user ID")
	}

	if !s.isWorkspaceAdmin(ctx, userID, wsID) {
		return fmt.Errorf("admin access required")
	}

	// Convert int roleID to UUID by looking up the role name
	roleName := "viewer"
	switch {
	case roleID == 1:
		roleName = "admin"
	case roleID == 2:
		roleName = "editor"
	}
	roleUUID, err := getOrCreateDefaultRoleID(ctx, s.repo, roleName)
	if err != nil {
		return fmt.Errorf("failed to resolve role: %w", err)
	}

	return s.repo.WorkspaceMember.UpdateRole(ctx, wsID, mUID, roleUUID)
}

// ListMembers returns workspace members
func (s *Service) ListMembers(ctx context.Context, userID, workspaceID string) ([]*models.WorkspaceMember, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}

	if !s.isWorkspaceMember(ctx, userID, wsID) {
		return nil, fmt.Errorf("access denied")
	}
	return s.repo.WorkspaceMember.ListByWorkspace(ctx, wsID)
}

// InviteToWorkspace creates invitation (admin only)
func (s *Service) InviteToWorkspace(ctx context.Context, userID, workspaceID string, req models.CreateInvitationRequest) (*models.InvitationDTO, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace ID")
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	if !s.isWorkspaceAdmin(ctx, userID, wsID) {
		return nil, fmt.Errorf("admin access required")
	}

	token := uuid.New().String()
	inv := &models.Invitation{
		ID:          uuid.New(),
		WorkspaceID: wsID,
		Email:       req.Email,
		RoleID:      req.RoleID,
		Token:       token,
		InvitedBy:   uid,
		ExpiresAt:   time.Now().Add(7 * 24 * time.Hour),
		CreatedAt:   time.Now(),
	}

	if err := s.repo.Invitation.Create(ctx, inv); err != nil {
		return nil, fmt.Errorf("failed to create invitation: %w", err)
	}

	// Send email or log
	if s.cfg.SMTPHost != "" {
		go func() {
			subject := "Workspace Invitation"
			body := fmt.Sprintf("You have been invited to join a workspace. Click here: %s/invite?token=%s", s.cfg.AppURL, token)
			msg := fmt.Sprintf("From: %s
To: %s
Subject: %s

%s", s.cfg.SMTPFrom, req.Email, subject, body)
			addr := fmt.Sprintf("%s:%d", s.cfg.SMTPHost, s.cfg.SMTPPort)
			if s.cfg.SMTPUser != "" {
				smtp.SendMail(addr, smtp.PlainAuth("", s.cfg.SMTPUser, s.cfg.SMTPPassword, s.cfg.SMTPHost), s.cfg.SMTPFrom, []string{req.Email}, []byte(msg))
			} else {
				smtp.SendMail(addr, nil, s.cfg.SMTPFrom, []string{req.Email}, []byte(msg))
			}
		}()
	} else {
		fmt.Printf("[SMTP not configured] Invite token for %s: %s
", req.Email, token)
	}

	return &models.InvitationDTO{
		ID:          inv.ID,
		WorkspaceID: inv.WorkspaceID,
		Email:       inv.Email,
		RoleID:      inv.RoleID,
		InvitedBy:   inv.InvitedBy,
		ExpiresAt:   inv.ExpiresAt,
		CreatedAt:   inv.CreatedAt,
	}, nil
}

// AcceptInvitation accepts an invitation token
func (s *Service) AcceptInvitation(ctx context.Context, token string) (*models.AuthResponse, error) {
	inv, err := s.repo.Invitation.GetByToken(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("invitation not found")
	}

	if time.Now().After(inv.ExpiresAt) {
		return nil, fmt.Errorf("invitation expired")
	}

	if inv.AcceptedAt != nil {
		return nil, fmt.Errorf("invitation already used")
	}

	// Find user by email
	user, _ := s.repo.User.GetByEmail(ctx, inv.Email)
	if user == nil {
		return nil, fmt.Errorf("please register first with the invited email")
	}

	// Add to workspace
	member := &models.WorkspaceMember{
		ID:          uuid.New(),
		WorkspaceID: inv.WorkspaceID,
		UserID:      user.ID,
		RoleID:      inv.RoleID,
		JoinedAt:    time.Now(),
	}
	if err := s.repo.WorkspaceMember.Add(ctx, member); err != nil {
		return nil, fmt.Errorf("failed to add to workspace: %w", err)
	}

	// Mark invitation accepted
	s.repo.Invitation.Accept(ctx, inv.ID, user.ID)

	return s.generateAuthResponse(ctx, user, getUserRoleName(user))
}

// Permission helper methods
func (s *Service) isWorkspaceMember(ctx context.Context, userID string, workspaceID uuid.UUID) bool {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return false
	}
	exists, err := s.repo.WorkspaceMember.IsMember(ctx, workspaceID, uid)
	return err == nil && exists
}

func (s *Service) isWorkspaceAdmin(ctx context.Context, userID string, workspaceID uuid.UUID) bool {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return false
	}
	member, err := s.repo.WorkspaceMember.GetByWorkspaceAndUser(ctx, workspaceID, uid)
	if err != nil || member == nil {
		return false
	}
	return member.Role != nil && member.Role.Name == "admin"
}

func (s *Service) isWorkspaceEditorOrAbove(ctx context.Context, userID string, workspaceID uuid.UUID) bool {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return false
	}
	member, err := s.repo.WorkspaceMember.GetByWorkspaceAndUser(ctx, workspaceID, uid)
	if err != nil || member == nil {
		return false
	}
	if member.Role == nil {
		return false
	}
	return member.Role.Name == "admin" || member.Role.Name == "editor"
}

func (s *Service) canAccessBoard(ctx context.Context, userID string, boardID uuid.UUID) bool {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return false
	}

	// Check board-specific permissions first
	_, err = s.repo.BoardPermission.GetByBoardAndUser(ctx, boardID, uid)
	if err == nil {
		return true
	}

	// Check workspace membership via board
	board, err := s.repo.Board.GetByID(ctx, boardID)
	if err != nil {
		return false
	}

	return s.isWorkspaceMember(ctx, userID, board.WorkspaceID)
}
