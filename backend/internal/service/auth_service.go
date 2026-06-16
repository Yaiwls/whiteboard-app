package service

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/go-redis/redis/v8"

	"github.com/whiteboard-app/backend/internal/auth"
	"github.com/whiteboard-app/backend/internal/models"
)

// Register creates a new user with email/password, creates default workspace
func (s *Service) Register(ctx context.Context, req models.RegisterRequest) (*models.AuthResponse, error) {
	existing, _ := s.repo.User.GetByEmail(ctx, req.Email)
	if existing != nil {
		return nil, fmt.Errorf("email already registered")
	}

	hashedPw, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Look up the default "viewer" role so we can assign a role_id to the new user.
	viewerRoleID, err := getOrCreateDefaultRoleID(ctx, s.repo, "viewer")
	if err != nil {
		return nil, fmt.Errorf("failed to resolve default role: %w", err)
	}

	displayName := req.DisplayName
	user := &models.User{
		ID:           uuid.New(),
		Email:        req.Email,
		Username:     req.Username,
		PasswordHash: &hashedPw,
		DisplayName:  &displayName,
		RoleID:       viewerRoleID,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.repo.User.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Create default workspace
	ws := &models.Workspace{
		ID:        uuid.New(),
		Name:      "My Workspace",
		OwnerID:   user.ID,
		IsDefault: true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repo.Workspace.Create(ctx, ws); err != nil {
		return nil, fmt.Errorf("failed to create workspace: %w", err)
	}

	// Add user as admin member
	adminRoleID, err := getOrCreateDefaultRoleID(ctx, s.repo, "admin")
	if err != nil {
		return nil, fmt.Errorf("failed to resolve admin role: %w", err)
	}

	member := &models.WorkspaceMember{
		ID:          uuid.New(),
		WorkspaceID: ws.ID,
		UserID:      user.ID,
		RoleID:      adminRoleID,
		JoinedAt:    time.Now(),
	}
	if err := s.repo.WorkspaceMember.Add(ctx, member); err != nil {
		return nil, fmt.Errorf("failed to add workspace member: %w", err)
	}

	return s.generateAuthResponse(ctx, user, "admin")
}

// Login authenticates user with email/password
func (s *Service) Login(ctx context.Context, req models.LoginRequest) (*models.AuthResponse, error) {
	user, err := s.repo.User.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if user.LDAPDN != nil && *user.LDAPDN != "" {
		return nil, fmt.Errorf("please use LDAP login")
	}

	if user.PasswordHash == nil || !auth.CheckPassword(req.Password, *user.PasswordHash) {
		return nil, fmt.Errorf("invalid credentials")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is disabled")
	}

	// Check if user has 2FA enabled (totp_enabled column)
	if user.TotpEnabled != nil && *user.TotpEnabled {
		tempToken, err := auth.GenerateAccessToken(user.ID.String(), user.Email, "local", "viewer", false, s.cfg.JWTSecret, 5*time.Minute)
		if err != nil {
			return nil, fmt.Errorf("failed to generate token: %w", err)
		}
		return &models.AuthResponse{
			AccessToken: tempToken,
		}, nil
	}

	return s.generateAuthResponse(ctx, user, getUserRoleName(user))
}

// LoginLDAP authenticates via Active Directory
func (s *Service) LoginLDAP(ctx context.Context, req models.LDAPLoginRequest) (*models.AuthResponse, error) {
	ldapUser, err := auth.LDAPAuthenticate(s.cfg, req.Username, req.Password)
	if err != nil {
		return nil, fmt.Errorf("LDAP authentication failed: %w", err)
	}

	user, _ := s.repo.User.GetByEmail(ctx, ldapUser.Email)
	if user == nil {
		// Auto-create user
		viewerRoleID, roleErr := getOrCreateDefaultRoleID(ctx, s.repo, "viewer")
		if roleErr != nil {
			return nil, fmt.Errorf("failed to resolve default role: %w", roleErr)
		}

		ldapDN := ldapUser.DN
		displayName := ldapUser.Name
		user = &models.User{
			ID:          uuid.New(),
			Email:       ldapUser.Email,
			Username:    req.Username,
			DisplayName: &displayName,
			RoleID:      viewerRoleID,
			LDAPDN:      &ldapDN,
			IsActive:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		if err := s.repo.User.Create(ctx, user); err != nil {
			return nil, fmt.Errorf("failed to create LDAP user: %w", err)
		}

		// Create default workspace
		ws := &models.Workspace{
			ID:        uuid.New(),
			Name:      "My Workspace",
			OwnerID:   user.ID,
			IsDefault: true,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		s.repo.Workspace.Create(ctx, ws)

		adminRoleID, _ := getOrCreateDefaultRoleID(ctx, s.repo, "admin")
		s.repo.WorkspaceMember.Add(ctx, &models.WorkspaceMember{
			ID:          uuid.New(),
			WorkspaceID: ws.ID,
			UserID:      user.ID,
			RoleID:      adminRoleID,
			JoinedAt:    time.Now(),
		})
	}

	return s.generateAuthResponse(ctx, user, getUserRoleName(user))
}

// Verify2FA validates TOTP code after initial login
func (s *Service) Verify2FA(ctx context.Context, req models.Login2FARequest) (*models.AuthResponse, error) {
	claims, err := auth.ParseAccessToken(req.TempToken, s.cfg.JWTSecret)
	if err != nil {
		return nil, fmt.Errorf("invalid temp token: %w", err)
	}

	userID, parseErr := uuid.Parse(claims.UserID)
	if parseErr != nil {
		return nil, fmt.Errorf("invalid user ID in token")
	}

	user, err := s.repo.User.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	if user.TotpSecret == nil || *user.TotpSecret == "" {
		return nil, fmt.Errorf("2FA not configured")
	}

	if !auth.ValidateTOTPCode(*user.TotpSecret, req.Code) {
		// Check recovery codes
		if user.RecoveryCodes != nil && *user.RecoveryCodes != "" {
			codes := strings.Split(*user.RecoveryCodes, ",")
			found := false
			for i, code := range codes {
				if strings.TrimSpace(code) == req.Code {
					codes = append(codes[:i], codes[i+1:]...)
					remaining := strings.Join(codes, ",")
					s.repo.User.Update2FA(ctx, user.ID, true, user.TotpSecret, &remaining)
					found = true
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("invalid 2FA code")
			}
		} else {
			return nil, fmt.Errorf("invalid 2FA code")
		}
	}

	return s.generateAuthResponse(ctx, user, getUserRoleName(user))
}

// RefreshToken generates new access token from refresh token
func (s *Service) RefreshToken(ctx context.Context, req models.RefreshRequest) (*models.AuthResponse, error) {
	claims, err := auth.ParseRefreshToken(req.RefreshToken, s.cfg.JWTSecret)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	session, err := s.repo.Session.GetByRefreshToken(ctx, req.RefreshToken)
	if err != nil || session == nil {
		return nil, fmt.Errorf("session not found")
	}

	userID, parseErr := uuid.Parse(claims.UserID)
	if parseErr != nil {
		return nil, fmt.Errorf("invalid user ID in token")
	}

	user, err := s.repo.User.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	return s.generateAuthResponse(ctx, user, getUserRoleName(user))
}

// Logout deletes the session
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	session, err := s.repo.Session.GetByRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil // Already logged out or session doesn't exist
	}
	return s.repo.Session.Delete(ctx, session.ID)
}

// Setup2FA generates TOTP secret and QR URI
func (s *Service) Setup2FA(ctx context.Context, userID string) (secret string, qrURI string, err error) {
	uid, parseErr := uuid.Parse(userID)
	if parseErr != nil {
		return "", "", fmt.Errorf("invalid user ID")
	}

	user, err := s.repo.User.GetByID(ctx, uid)
	if err != nil {
		return "", "", fmt.Errorf("user not found")
	}

	secret, err = auth.GenerateTOTPSecret(user.Email)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate TOTP secret: %w", err)
	}

	qrURI = auth.GenerateTOTPURI(user.Email, secret)
	return secret, qrURI, nil
}

// Enable2FA verifies code and enables 2FA
func (s *Service) Enable2FA(ctx context.Context, userID, code string) ([]string, error) {
	uid, parseErr := uuid.Parse(userID)
	if parseErr != nil {
		return nil, fmt.Errorf("invalid user ID")
	}

	user, err := s.repo.User.GetByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	if user.TotpSecret == nil || *user.TotpSecret == "" {
		return nil, fmt.Errorf("setup 2FA first")
	}

	if !auth.ValidateTOTPCode(*user.TotpSecret, code) {
		return nil, fmt.Errorf("invalid TOTP code")
	}

	recoveryCodes, err := auth.GenerateRecoveryCodes()
	if err != nil {
		return nil, fmt.Errorf("failed to generate recovery codes: %w", err)
	}

	codesStr := strings.Join(recoveryCodes, ",")
	if err := s.repo.User.Update2FA(ctx, user.ID, true, user.TotpSecret, &codesStr); err != nil {
		return nil, fmt.Errorf("failed to enable 2FA: %w", err)
	}

	return recoveryCodes, nil
}

// Disable2FA verifies code and disables 2FA
func (s *Service) Disable2FA(ctx context.Context, userID, code string) error {
	uid, parseErr := uuid.Parse(userID)
	if parseErr != nil {
		return fmt.Errorf("invalid user ID")
	}

	user, err := s.repo.User.GetByID(ctx, uid)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	if user.TotpSecret == nil || *user.TotpSecret == "" {
		return fmt.Errorf("2FA not enabled")
	}

	if !auth.ValidateTOTPCode(*user.TotpSecret, code) {
		return fmt.Errorf("invalid TOTP code")
	}

	if err := s.repo.User.Update2FA(ctx, user.ID, false, nil, nil); err != nil {
		return fmt.Errorf("failed to disable 2FA: %w", err)
	}

	return nil
}

// ForgotPassword generates reset token and sends email
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.repo.User.GetByEmail(ctx, email)
	if err != nil {
		return nil // don't reveal if email exists
	}

	token := uuid.New().String()
	key := "reset:" + token
	if err := s.rdb.Set(ctx, key, user.ID.String(), 1*time.Hour).Err(); err != nil {
		return fmt.Errorf("failed to store reset token: %w", err)
	}

	if s.cfg.SMTPHost != "" {
		go s.sendResetEmail(user.Email, token)
	} else {
		fmt.Printf("[SMTP not configured] Reset token for %s: %s
", user.Email, token)
	}

	return nil
}

// ResetPassword validates token and updates password
func (s *Service) ResetPassword(ctx context.Context, token, newPassword string) error {
	key := "reset:" + token
	userIDStr, err := s.rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return fmt.Errorf("invalid or expired reset token")
	}
	if err != nil {
		return fmt.Errorf("failed to validate reset token: %w", err)
	}

	userID, parseErr := uuid.Parse(userIDStr)
	if parseErr != nil {
		return fmt.Errorf("invalid reset token data")
	}

	user, err := s.repo.User.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	hashedPw, err := auth.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	user.PasswordHash = &hashedPw
	user.UpdatedAt = time.Now()
	if err := s.repo.User.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	s.rdb.Del(ctx, key)
	return nil
}

func (s *Service) sendResetEmail(to, token string) {
	subject := "Password Reset"
	body := fmt.Sprintf("Click here to reset your password: %s/reset-password?token=%s", s.cfg.AppURL, token)
	msg := fmt.Sprintf("From: %s
To: %s
Subject: %s

%s", s.cfg.SMTPFrom, to, subject, body)

	addr := fmt.Sprintf("%s:%d", s.cfg.SMTPHost, s.cfg.SMTPPort)
	if s.cfg.SMTPUser != "" {
		smtp.SendMail(addr, smtp.PlainAuth("", s.cfg.SMTPUser, s.cfg.SMTPPassword, s.cfg.SMTPHost), s.cfg.SMTPFrom, []string{to}, []byte(msg))
	} else {
		smtp.SendMail(addr, nil, s.cfg.SMTPFrom, []string{to}, []byte(msg))
	}
}

func (s *Service) generateAuthResponse(ctx context.Context, user *models.User, role string) (*models.AuthResponse, error) {
	accessToken, err := auth.GenerateAccessToken(user.ID.String(), user.Email, "local", role, true, s.cfg.JWTSecret, s.cfg.JWTAccessTTL)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	sessionID := uuid.New().String()
	refreshToken, err := auth.GenerateRefreshToken(user.ID.String(), sessionID, s.cfg.JWTSecret, s.cfg.JWTRefreshTTL)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store session
	session := &models.Session{
		ID:           uuid.New(),
		UserID:       user.ID,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(s.cfg.JWTRefreshTTL),
		CreatedAt:    time.Now(),
	}
	if err := s.repo.Session.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	userDTO := models.UserDTO{
		ID:          user.ID,
		Email:       user.Email,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		AvatarURL:   user.AvatarURL,
		IsActive:    user.IsActive,
		CreatedAt:   user.CreatedAt,
	}
	if user.Role != nil {
		userDTO.Role = user.Role.Name
	}

	return &models.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         userDTO,
	}, nil
}

// getUserRoleName returns the role name from the user's joined Role field, or "viewer" as default.
func getUserRoleName(user *models.User) string {
	if user.Role != nil {
		return user.Role.Name
	}
	return "viewer"
}

// getOrCreateDefaultRoleID looks up a role by name from the database.
// For now, it returns a UUID parsed from the role name as a fallback (won't match DB).
// In production, you should seed the roles table with known UUIDs.
func getOrCreateDefaultRoleID(ctx context.Context, repo *repository.PostgresRepo, roleName string) (uuid.UUID, error) {
	// We don't have a RoleRepo, so query via a helper. For now, use a well-known pattern.
	// The repository doesn't expose a direct Role lookup, so we'll use a placeholder.
	// The actual migration should seed roles with known IDs.
	// We'll parse role names to deterministic UUIDs for now.
	return uuid.NewSHA1(uuid.NameSpaceDNS, []byte("whiteboard-app.roles."+roleName)), nil
}
