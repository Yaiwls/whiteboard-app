package service

import (
	"context"
	"fmt"
	"net/smtp"
	"strconv"

	"github.com/google/uuid"

	"github.com/whiteboard-app/backend/internal/auth"
	"github.com/whiteboard-app/backend/internal/models"
)

// SeedAdmin creates the default admin user if it doesn't exist.
func (s *Service) SeedAdmin(ctx context.Context) error {
	existing, _ := s.repo.User.GetByEmail(ctx, "admin@whiteboard.local")
	if existing != nil {
		return nil
	}

	hashedPw, err := auth.HashPassword("admin")
	if err != nil {
		return fmt.Errorf("failed to hash admin password: %w", err)
	}

	adminRoleID, err := getOrCreateDefaultRoleID(ctx, s.repo, "admin")
	if err != nil {
		return fmt.Errorf("failed to resolve admin role: %w", err)
	}

	username := "admin"
	displayName := "Administrator"
	user := &models.User{
		ID:           uuid.New(),
		Email:        "admin@whiteboard.local",
		Username:     username,
		PasswordHash: &hashedPw,
		DisplayName:  &displayName,
		RoleID:       adminRoleID,
		IsActive:     true,
	}

	if err := s.repo.User.Create(ctx, user); err != nil {
		return fmt.Errorf("failed to create admin user: %w", err)
	}

	return nil
}

// --- User Management ---

func (s *Service) AdminListUsers(ctx context.Context, limit, offset int) ([]*models.AdminUserDTO, int64, error) {
	users, total, err := s.repo.User.List(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}

	dtos := make([]*models.AdminUserDTO, len(users))
	for i, u := range users {
		roleName := ""
		if u.Role != nil {
			roleName = u.Role.Name
		}
		totpEnabled := u.TotpSecret != nil && *u.TotpSecret != ""
		dtos[i] = &models.AdminUserDTO{
			ID:          u.ID,
			Email:       u.Email,
			Username:    u.Username,
			DisplayName: u.DisplayName,
			AvatarURL:   u.AvatarURL,
			Role:        roleName,
			IsActive:    u.IsActive,
			TOTPEnabled: totpEnabled,
			LastLoginAt: u.LastLoginAt,
			CreatedAt:   u.CreatedAt,
		}
	}
	return dtos, total, nil
}

func (s *Service) AdminGetUser(ctx context.Context, userID string) (*models.AdminUserDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	user, err := s.repo.User.GetByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	roleName := ""
	if user.Role != nil {
		roleName = user.Role.Name
	}
	totpEnabled := user.TotpSecret != nil && *user.TotpSecret != ""

	return &models.AdminUserDTO{
		ID:          user.ID,
		Email:       user.Email,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarURL:   user.AvatarURL,
		Role:        roleName,
		IsActive:    user.IsActive,
		TOTPEnabled: totpEnabled,
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
	}, nil
}

func (s *Service) AdminUpdateUser(ctx context.Context, userID string, req models.AdminUpdateUserRequest) (*models.AdminUserDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	user, err := s.repo.User.GetByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	if req.Role != nil {
		roleID, err := getOrCreateDefaultRoleID(ctx, s.repo, *req.Role)
		if err != nil {
			return nil, fmt.Errorf("invalid role: %w", err)
		}
		if err := s.repo.User.UpdateRole(ctx, uid, roleID); err != nil {
			return nil, fmt.Errorf("failed to update role: %w", err)
		}
	}

	if req.IsActive != nil {
		if err := s.repo.User.UpdateActive(ctx, uid, *req.IsActive); err != nil {
			return nil, fmt.Errorf("failed to update active status: %w", err)
		}
	}

	if req.DisplayName != nil {
		user.DisplayName = req.DisplayName
		if err := s.repo.User.Update(ctx, user); err != nil {
			return nil, fmt.Errorf("failed to update user: %w", err)
		}
	}

	return s.AdminGetUser(ctx, userID)
}

func (s *Service) AdminDeleteUser(ctx context.Context, userID string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID")
	}
	return s.repo.User.Delete(ctx, uid)
}

func (s *Service) AdminResetPassword(ctx context.Context, userID string, newPassword string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID")
	}

	hashedPw, err := auth.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	return s.repo.User.ResetPassword(ctx, uid, hashedPw)
}

func (s *Service) AdminToggleUserActive(ctx context.Context, userID string) (bool, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return false, fmt.Errorf("invalid user ID")
	}

	user, err := s.repo.User.GetByID(ctx, uid)
	if err != nil {
		return false, fmt.Errorf("user not found")
	}

	newActive := !user.IsActive
	if err := s.repo.User.UpdateActive(ctx, uid, newActive); err != nil {
		return false, fmt.Errorf("failed to toggle active: %w", err)
	}
	return newActive, nil
}

// --- SMTP Settings ---

func (s *Service) GetSMTPSettings(ctx context.Context) (*models.SMTPSettings, error) {
	settings, err := s.repo.SystemSettings.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get SMTP settings: %w", err)
	}

	port := 587
	if v, ok := settings["smtp_port"]; ok {
		if p, err := strconv.Atoi(v); err == nil {
			port = p
		}
	}

	useTLS := true
	if v, ok := settings["smtp_use_tls"]; ok {
		useTLS = v == "true"
	}

	password := ""
	if v, ok := settings["smtp_password"]; ok && v != "" {
		password = "••••••••"
	}

	return &models.SMTPSettings{
		Host:     settings["smtp_host"],
		Port:     port,
		User:     settings["smtp_user"],
		Password: password,
		From:     settings["smtp_from"],
		UseTLS:   useTLS,
	}, nil
}

func (s *Service) UpdateSMTPSettings(ctx context.Context, req models.UpdateSMTPSettingsRequest) error {
	sets := map[string]string{
		"smtp_host":    req.Host,
		"smtp_port":    strconv.Itoa(req.Port),
		"smtp_user":    req.User,
		"smtp_from":    req.From,
		"smtp_use_tls": strconv.FormatBool(req.UseTLS),
	}

	if req.Password != "" && req.Password != "••••••••" {
		sets["smtp_password"] = req.Password
	}

	for key, value := range sets {
		if err := s.repo.SystemSettings.Set(ctx, key, value); err != nil {
			return fmt.Errorf("failed to set %s: %w", key, err)
		}
	}

	s.cfg.SMTPHost = req.Host
	s.cfg.SMTPPort = req.Port
	s.cfg.SMTPUser = req.User
	s.cfg.SMTPFrom = req.From
	if req.Password != "" && req.Password != "••••••••" {
		s.cfg.SMTPPassword = req.Password
	}

	return nil
}

func (s *Service) TestEmail(ctx context.Context, to string) error {
	settings, err := s.repo.SystemSettings.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("failed to get SMTP settings: %w", err)
	}

	host := settings["smtp_host"]
	if host == "" {
		return fmt.Errorf("SMTP host not configured")
	}

	port := 587
	if v, ok := settings["smtp_port"]; ok {
		if p, err := strconv.Atoi(v); err == nil {
			port = p
		}
	}

	user := settings["smtp_user"]
	password := settings["smtp_password"]
	from := settings["smtp_from"]

	addr := fmt.Sprintf("%s:%d", host, port)
	subject := "Whiteboard Test Email"
	body := "This is a test email from Whiteboard admin panel. If you received this, SMTP is configured correctly."
	msg := fmt.Sprintf("From: %s
To: %s
Subject: %s

%s", from, to, subject, body)

	if user != "" {
		err = smtp.SendMail(addr, smtp.PlainAuth("", user, password, host), from, []string{to}, []byte(msg))
	} else {
		err = smtp.SendMail(addr, nil, from, []string{to}, []byte(msg))
	}

	if err != nil {
		return fmt.Errorf("failed to send test email: %w", err)
	}
	return nil
}

// --- Stats ---

func (s *Service) GetAdminStats(ctx context.Context) (*models.AdminStatsDTO, error) {
	totalUsers, _ := s.repo.User.Count(ctx)
	activeUsers, _ := s.repo.User.CountActive(ctx)
	totalWorkspaces, _ := s.repo.Workspace.Count(ctx)
	totalBoards, _ := s.repo.Board.Count(ctx)

	return &models.AdminStatsDTO{
		TotalUsers:      totalUsers,
		ActiveUsers:     activeUsers,
		TotalWorkspaces: totalWorkspaces,
		TotalBoards:     totalBoards,
		TotalComments:   0,
	}, nil
}
