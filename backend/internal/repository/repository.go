package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/whiteboard-app/backend/internal/models"
)

var ErrNotFound = errors.New("record not found")
var ErrAlreadyExists = errors.New("record already exists")

// ─── Interfaces ───

type UserRepo interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Update2FA(ctx context.Context, userID uuid.UUID, totpEnabled bool, totpSecret *string, recoveryCodes *string) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]*models.User, int64, error)
	GetByIDWithRole(ctx context.Context, id uuid.UUID) (*models.User, error)
	UpdateRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) error
	UpdateActive(ctx context.Context, userID uuid.UUID, isActive bool) error
	ResetPassword(ctx context.Context, userID uuid.UUID, passwordHash string) error
	CountActive(ctx context.Context) (int64, error)
	Count(ctx context.Context) (int64, error)
}

type WorkspaceRepo interface {
	Create(ctx context.Context, ws *models.Workspace) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Workspace, error)
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Workspace, error)
	Update(ctx context.Context, ws *models.Workspace) error
	Delete(ctx context.Context, id uuid.UUID) error
	Count(ctx context.Context) (int64, error)
}

type WorkspaceMemberRepo interface {
	Add(ctx context.Context, member *models.WorkspaceMember) error
	GetByWorkspaceAndUser(ctx context.Context, workspaceID, userID uuid.UUID) (*models.WorkspaceMember, error)
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]*models.WorkspaceMember, error)
	UpdateRole(ctx context.Context, workspaceID, userID uuid.UUID, roleID uuid.UUID) error
	Remove(ctx context.Context, workspaceID, userID uuid.UUID) error
	IsMember(ctx context.Context, workspaceID, userID uuid.UUID) (bool, error)
}

type FolderRepo interface {
	Create(ctx context.Context, folder *models.Folder) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Folder, error)
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]*models.Folder, error)
	ListByParent(ctx context.Context, parentID uuid.UUID) ([]*models.Folder, error)
	Update(ctx context.Context, folder *models.Folder) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type BoardRepo interface {
	Create(ctx context.Context, board *models.Board) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Board, error)
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]*models.Board, error)
	ListByFolder(ctx context.Context, folderID uuid.UUID) ([]*models.Board, error)
	Update(ctx context.Context, board *models.Board) error
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateSnapshot(ctx context.Context, id uuid.UUID, data json.RawMessage, updatedBy uuid.UUID) error
	Count(ctx context.Context) (int64, error)
}

type BoardHistoryRepo interface {
	Create(ctx context.Context, history *models.BoardHistory) error
	ListByBoard(ctx context.Context, boardID uuid.UUID, limit, offset int) ([]*models.BoardHistory, error)
	GetByRevision(ctx context.Context, boardID uuid.UUID, revision int) (*models.BoardHistory, error)
	GetLatestRevision(ctx context.Context, boardID uuid.UUID) (*models.BoardHistory, error)
	GetByBoardAndRevision(ctx context.Context, boardID uuid.UUID, revision int) (*models.BoardHistory, error)
}

type BoardPermissionRepo interface {
	Set(ctx context.Context, perm *models.BoardPermission) error
	GetByBoardAndUser(ctx context.Context, boardID, userID uuid.UUID) (*models.BoardPermission, error)
	ListByBoard(ctx context.Context, boardID uuid.UUID) ([]*models.BoardPermission, error)
	Delete(ctx context.Context, boardID, userID uuid.UUID) error
}

type SessionRepo interface {
	Create(ctx context.Context, session *models.Session) error
	GetByRefreshToken(ctx context.Context, refreshToken string) (*models.Session, error)
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteByUserID(ctx context.Context, userID uuid.UUID) error
}

type InvitationRepo interface {
	Create(ctx context.Context, inv *models.Invitation) error
	GetByToken(ctx context.Context, token string) (*models.Invitation, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Invitation, error)
	Accept(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]*models.Invitation, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type BoardShareLinkRepo interface {
	Create(ctx context.Context, link *models.BoardShareLink) error
	GetByToken(ctx context.Context, token string) (*models.BoardShareLink, error)
	ListByBoard(ctx context.Context, boardID uuid.UUID) ([]*models.BoardShareLink, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type BoardTemplateRepo interface {
	Create(ctx context.Context, template *models.BoardTemplate) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.BoardTemplate, error)
	List(ctx context.Context, category *string) ([]*models.BoardTemplate, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type BoardCommentRepo interface {
	Create(ctx context.Context, comment *models.BoardComment) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.BoardComment, error)
	ListByBoard(ctx context.Context, boardID uuid.UUID) ([]*models.BoardComment, error)
	ListByShape(ctx context.Context, boardID uuid.UUID, shapeID string) ([]*models.BoardComment, error)
	Update(ctx context.Context, comment *models.BoardComment) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type ChatMessageRepo interface {
	Create(ctx context.Context, msg *models.ChatMessage) error
	ListByBoard(ctx context.Context, boardID uuid.UUID, limit, offset int) ([]*models.ChatMessage, error)
}

type NotificationRepo interface {
	Create(ctx context.Context, notification *models.Notification) error
	ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.Notification, error)
	GetUnreadCount(ctx context.Context, userID uuid.UUID) (int64, error)
	MarkRead(ctx context.Context, id uuid.UUID) error
	MarkAllRead(ctx context.Context, userID uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type MiroImportRepo interface {
	Create(ctx context.Context, imp *models.MiroImport) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.MiroImport, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]*models.MiroImport, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string, itemsImported int, errMsg *string) error
}

type SystemSettingsRepo interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string) error
	GetAll(ctx context.Context) (map[string]string, error)
}

// ─── PostgresRepo: composite of all sub-repos ───

// PostgresRepo implements all repository interfaces via embedded sub-repos.
type PostgresRepo struct {
	User            *userRepo
	Workspace       *workspaceRepo
	WorkspaceMember *workspaceMemberRepo
	Folder          *folderRepo
	Board           *boardRepo
	BoardHistory    *boardHistoryRepo
	BoardPermission *boardPermissionRepo
	Session         *sessionRepo
	Invitation      *invitationRepo
	BoardShareLink  *boardShareLinkRepo
	BoardTemplate   *boardTemplateRepo
	BoardComment    *boardCommentRepo
	ChatMessage     *chatMessageRepo
	Notification    *notificationRepo
	MiroImport      *miroImportRepo
	SystemSettings  *systemSettingsRepo
}

// NewPostgresRepo creates a new PostgresRepo with all sub-repositories.
func NewPostgresRepo(pool *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{
		User:            &userRepo{pool: pool},
		Workspace:       &workspaceRepo{pool: pool},
		WorkspaceMember: &workspaceMemberRepo{pool: pool},
		Folder:          &folderRepo{pool: pool},
		Board:           &boardRepo{pool: pool},
		BoardHistory:    &boardHistoryRepo{pool: pool},
		BoardPermission: &boardPermissionRepo{pool: pool},
		Session:         &sessionRepo{pool: pool},
		Invitation:      &invitationRepo{pool: pool},
		BoardShareLink:  &boardShareLinkRepo{pool: pool},
		BoardTemplate:   &boardTemplateRepo{pool: pool},
		BoardComment:    &boardCommentRepo{pool: pool},
		ChatMessage:     &chatMessageRepo{pool: pool},
		Notification:    &notificationRepo{pool: pool},
		MiroImport:      &miroImportRepo{pool: pool},
		SystemSettings:  &systemSettingsRepo{pool: pool},
	}
}

// ─── Helpers ───

func getRoleIDByName(ctx context.Context, pool *pgxpool.Pool, name string) (uuid.UUID, error) {
	var id uuid.UUID
	err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE name = $1`, name).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("get role id by name %q: %w", name, err)
	}
	return id, nil
}

// ─── User Repository ───

type userRepo struct {
	pool *pgxpool.Pool
}

func (r *userRepo) Create(ctx context.Context, user *models.User) error {
	query := `INSERT INTO users (id, email, username, password_hash, display_name, avatar_url, role_id, ldap_dn, is_active, last_login_at, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
	_, err := r.pool.Exec(ctx, query,
		user.ID, user.Email, user.Username, user.PasswordHash,
		user.DisplayName, user.AvatarURL, user.RoleID, user.LDAPDN,
		user.IsActive, user.LastLoginAt, user.CreatedAt, user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (r *userRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var u models.User
	query := `SELECT u.id, u.email, u.username, u.password_hash, u.display_name, u.avatar_url,
	          u.role_id, u.ldap_dn, u.is_active, u.last_login_at, u.created_at, u.updated_at,
	          r.id, r.name, r.description, r.created_at
	          FROM users u
	          JOIN roles r ON u.role_id = r.id
	          WHERE u.id = $1`
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.DisplayName, &u.AvatarURL,
		&u.RoleID, &u.LDAPDN, &u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
		&u.Role.ID, &u.Role.Name, &u.Role.Description, &u.Role.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return &u, nil
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	query := `SELECT u.id, u.email, u.username, u.password_hash, u.display_name, u.avatar_url,
	          u.role_id, u.ldap_dn, u.is_active, u.last_login_at, u.created_at, u.updated_at,
	          r.id, r.name, r.description, r.created_at
	          FROM users u
	          JOIN roles r ON u.role_id = r.id
	          WHERE u.email = $1`
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.DisplayName, &u.AvatarURL,
		&u.RoleID, &u.LDAPDN, &u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
		&u.Role.ID, &u.Role.Name, &u.Role.Description, &u.Role.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return &u, nil
}

func (r *userRepo) Update(ctx context.Context, user *models.User) error {
	query := `UPDATE users SET email = $2, username = $3, password_hash = $4, display_name = $5,
	          avatar_url = $6, role_id = $7, ldap_dn = $8, is_active = $9, last_login_at = $10,
	          updated_at = $11
	          WHERE id = $1`
	result, err := r.pool.Exec(ctx, query,
		user.ID, user.Email, user.Username, user.PasswordHash,
		user.DisplayName, user.AvatarURL, user.RoleID, user.LDAPDN,
		user.IsActive, user.LastLoginAt, user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Update2FA updates the 2FA-related fields for a user (totp_enabled, totp_secret, recovery_codes).
// These columns may not exist in the initial schema; they are expected to be added via migration.
func (r *userRepo) Update2FA(ctx context.Context, userID uuid.UUID, totpEnabled bool, totpSecret *string, recoveryCodes *string) error {
	query := `UPDATE users SET totp_enabled = $2, totp_secret = $3, recovery_codes = $4, updated_at = $5
	          WHERE id = $1`
	result, err := r.pool.Exec(ctx, query,
		userID, totpEnabled, totpSecret, recoveryCodes, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("update user 2fa: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *userRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// List returns a paginated list of users and the total count.
func (r *userRepo) List(ctx context.Context, limit, offset int) ([]*models.User, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	query := `SELECT u.id, u.email, u.username, u.password_hash, u.display_name, u.avatar_url,
	          u.role_id, u.ldap_dn, u.is_active, u.last_login_at, u.created_at, u.updated_at,
	          r.id, r.name, r.description, r.created_at
	          FROM users u
	          JOIN roles r ON u.role_id = r.id
	          ORDER BY u.created_at DESC
	          LIMIT $1 OFFSET $2`
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var result []*models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(
			&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.DisplayName, &u.AvatarURL,
			&u.RoleID, &u.LDAPDN, &u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
			&u.Role.ID, &u.Role.Name, &u.Role.Description, &u.Role.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan user: %w", err)
		}
		result = append(result, &u)
	}
	return result, total, rows.Err()
}

// ─── Workspace Repository ───

type workspaceRepo struct {
	pool *pgxpool.Pool
}

func (r *workspaceRepo) Create(ctx context.Context, ws *models.Workspace) error {
	query := `INSERT INTO workspaces (id, name, description, owner_id, is_default, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.pool.Exec(ctx, query,
		ws.ID, ws.Name, ws.Description, ws.OwnerID, ws.IsDefault, ws.CreatedAt, ws.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create workspace: %w", err)
	}
	return nil
}

func (r *workspaceRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Workspace, error) {
	var ws models.Workspace
	query := `SELECT id, name, description, owner_id, is_default, created_at, updated_at
	          FROM workspaces WHERE id = $1`
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&ws.ID, &ws.Name, &ws.Description, &ws.OwnerID, &ws.IsDefault, &ws.CreatedAt, &ws.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get workspace: %w", err)
	}
	return &ws, nil
}

func (r *workspaceRepo) ListByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Workspace, error) {
	query := `SELECT w.id, w.name, w.description, w.owner_id, w.is_default, w.created_at, w.updated_at
	          FROM workspaces w
	          JOIN workspace_members wm ON w.id = wm.workspace_id
	          WHERE wm.user_id = $1
	          ORDER BY w.updated_at DESC`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list workspaces by user: %w", err)
	}
	defer rows.Close()

	var result []*models.Workspace
	for rows.Next() {
		var ws models.Workspace
		if err := rows.Scan(
			&ws.ID, &ws.Name, &ws.Description, &ws.OwnerID, &ws.IsDefault, &ws.CreatedAt, &ws.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan workspace: %w", err)
		}
		result = append(result, &ws)
	}
	return result, rows.Err()
}

func (r *workspaceRepo) Update(ctx context.Context, ws *models.Workspace) error {
	query := `UPDATE workspaces SET name = $2, description = $3, is_default = $4, updated_at = $5 WHERE id = $1`
	result, err := r.pool.Exec(ctx, query, ws.ID, ws.Name, ws.Description, ws.IsDefault, ws.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update workspace: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *workspaceRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM workspaces WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete workspace: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ─── WorkspaceMember Repository ───

type workspaceMemberRepo struct {
	pool *pgxpool.Pool
}

func (r *workspaceMemberRepo) Add(ctx context.Context, member *models.WorkspaceMember) error {
	query := `INSERT INTO workspace_members (id, workspace_id, user_id, role_id, joined_at)
	          VALUES ($1, $2, $3, $4, $5)`
	_, err := r.pool.Exec(ctx, query,
		member.ID, member.WorkspaceID, member.UserID, member.RoleID, member.JoinedAt,
	)
	if err != nil {
		return fmt.Errorf("add workspace member: %w", err)
	}
	return nil
}

func (r *workspaceMemberRepo) GetByWorkspaceAndUser(ctx context.Context, workspaceID, userID uuid.UUID) (*models.WorkspaceMember, error) {
	var m models.WorkspaceMember
	query := `SELECT wm.id, wm.workspace_id, wm.user_id, wm.role_id, wm.joined_at,
	          r.id, r.name, r.description, r.created_at,
	          u.id, u.email, u.username, u.display_name, u.avatar_url, u.role_id, u.ldap_dn, u.is_active, u.last_login_at, u.created_at, u.updated_at
	          FROM workspace_members wm
	          JOIN roles r ON wm.role_id = r.id
	          JOIN users u ON wm.user_id = u.id
	          WHERE wm.workspace_id = $1 AND wm.user_id = $2`
	err := r.pool.QueryRow(ctx, query, workspaceID, userID).Scan(
		&m.ID, &m.WorkspaceID, &m.UserID, &m.RoleID, &m.JoinedAt,
		&m.Role.ID, &m.Role.Name, &m.Role.Description, &m.Role.CreatedAt,
		&m.User.ID, &m.User.Email, &m.User.Username, &m.User.DisplayName, &m.User.AvatarURL,
		&m.User.RoleID, &m.User.LDAPDN, &m.User.IsActive, &m.User.LastLoginAt,
		&m.User.CreatedAt, &m.User.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get workspace member: %w", err)
	}
	return &m, nil
}

func (r *workspaceMemberRepo) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]*models.WorkspaceMember, error) {
	query := `SELECT wm.id, wm.workspace_id, wm.user_id, wm.role_id, wm.joined_at,
	          r.id, r.name, r.description, r.created_at,
	          u.id, u.email, u.username, u.display_name, u.avatar_url, u.role_id, u.ldap_dn, u.is_active, u.last_login_at, u.created_at, u.updated_at
	          FROM workspace_members wm
	          JOIN roles r ON wm.role_id = r.id
	          JOIN users u ON wm.user_id = u.id
	          WHERE wm.workspace_id = $1
	          ORDER BY wm.joined_at ASC`
	rows, err := r.pool.Query(ctx, query, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("list workspace members: %w", err)
	}
	defer rows.Close()

	var result []*models.WorkspaceMember
	for rows.Next() {
		var m models.WorkspaceMember
		if err := rows.Scan(
			&m.ID, &m.WorkspaceID, &m.UserID, &m.RoleID, &m.JoinedAt,
			&m.Role.ID, &m.Role.Name, &m.Role.Description, &m.Role.CreatedAt,
			&m.User.ID, &m.User.Email, &m.User.Username, &m.User.DisplayName, &m.User.AvatarURL,
			&m.User.RoleID, &m.User.LDAPDN, &m.User.IsActive, &m.User.LastLoginAt,
			&m.User.CreatedAt, &m.User.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan workspace member: %w", err)
		}
		result = append(result, &m)
	}
	return result, rows.Err()
}

func (r *workspaceMemberRepo) UpdateRole(ctx context.Context, workspaceID, userID uuid.UUID, roleID uuid.UUID) error {
	result, err := r.pool.Exec(ctx,
		`UPDATE workspace_members SET role_id = $3 WHERE workspace_id = $1 AND user_id = $2`,
		workspaceID, userID, roleID)
	if err != nil {
		return fmt.Errorf("update member role: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *workspaceMemberRepo) Remove(ctx context.Context, workspaceID, userID uuid.UUID) error {
	result, err := r.pool.Exec(ctx,
		`DELETE FROM workspace_members WHERE workspace_id = $1 AND user_id = $2`,
		workspaceID, userID)
	if err != nil {
		return fmt.Errorf("remove workspace member: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// IsMember returns true if the user is a member of the workspace.
func (r *workspaceMemberRepo) IsMember(ctx context.Context, workspaceID, userID uuid.UUID) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM workspace_members WHERE workspace_id = $1 AND user_id = $2)`
	err := r.pool.QueryRow(ctx, query, workspaceID, userID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check workspace membership: %w", err)
	}
	return exists, nil
}

// ─── Folder Repository ───

type folderRepo struct {
	pool *pgxpool.Pool
}

func (r *folderRepo) Create(ctx context.Context, folder *models.Folder) error {
	query := `INSERT INTO folders (id, workspace_id, parent_id, name, created_by, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.pool.Exec(ctx, query,
		folder.ID, folder.WorkspaceID, folder.ParentID, folder.Name, folder.CreatedBy, folder.CreatedAt, folder.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create folder: %w", err)
	}
	return nil
}

func (r *folderRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Folder, error) {
	var f models.Folder
	query := `SELECT id, workspace_id, parent_id, name, created_by, created_at, updated_at
	          FROM folders WHERE id = $1`
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&f.ID, &f.WorkspaceID, &f.ParentID, &f.Name, &f.CreatedBy, &f.CreatedAt, &f.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get folder: %w", err)
	}
	return &f, nil
}

func (r *folderRepo) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]*models.Folder, error) {
	query := `SELECT id, workspace_id, parent_id, name, created_by, created_at, updated_at
	          FROM folders WHERE workspace_id = $1 ORDER BY name ASC`
	rows, err := r.pool.Query(ctx, query, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("list folders by workspace: %w", err)
	}
	defer rows.Close()

	var result []*models.Folder
	for rows.Next() {
		var f models.Folder
		if err := rows.Scan(
			&f.ID, &f.WorkspaceID, &f.ParentID, &f.Name, &f.CreatedBy, &f.CreatedAt, &f.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan folder: %w", err)
		}
		result = append(result, &f)
	}
	return result, rows.Err()
}

func (r *folderRepo) ListByParent(ctx context.Context, parentID uuid.UUID) ([]*models.Folder, error) {
	query := `SELECT id, workspace_id, parent_id, name, created_by, created_at, updated_at
	          FROM folders WHERE parent_id = $1 ORDER BY name ASC`
	rows, err := r.pool.Query(ctx, query, parentID)
	if err != nil {
		return nil, fmt.Errorf("list folders by parent: %w", err)
	}
	defer rows.Close()

	var result []*models.Folder
	for rows.Next() {
		var f models.Folder
		if err := rows.Scan(
			&f.ID, &f.WorkspaceID, &f.ParentID, &f.Name, &f.CreatedBy, &f.CreatedAt, &f.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan folder: %w", err)
		}
		result = append(result, &f)
	}
	return result, rows.Err()
}

func (r *folderRepo) Update(ctx context.Context, folder *models.Folder) error {
	query := `UPDATE folders SET name = $2, parent_id = $3, updated_at = $4 WHERE id = $1`
	result, err := r.pool.Exec(ctx, query, folder.ID, folder.Name, folder.ParentID, folder.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update folder: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *folderRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM folders WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete folder: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ─── Board Repository ───

type boardRepo struct {
	pool *pgxpool.Pool
}

func (r *boardRepo) Create(ctx context.Context, board *models.Board) error {
	query := `INSERT INTO boards (id, workspace_id, folder_id, title, description, thumbnail_url, data, width, height, background, is_public, created_by, updated_by, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`
	_, err := r.pool.Exec(ctx, query,
		board.ID, board.WorkspaceID, board.FolderID, board.Title, board.Description,
		board.ThumbnailURL, board.Data, board.Width, board.Height, board.Background,
		board.IsPublic, board.CreatedBy, board.UpdatedBy, board.CreatedAt, board.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create board: %w", err)
	}
	return nil
}

func (r *boardRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Board, error) {
	var b models.Board
	query := `SELECT id, workspace_id, folder_id, title, description, thumbnail_url, data,
	          width, height, background, is_public, created_by, updated_by, created_at, updated_at
	          FROM boards WHERE id = $1`
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&b.ID, &b.WorkspaceID, &b.FolderID, &b.Title, &b.Description, &b.ThumbnailURL,
		&b.Data, &b.Width, &b.Height, &b.Background, &b.IsPublic,
		&b.CreatedBy, &b.UpdatedBy, &b.CreatedAt, &b.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get board: %w", err)
	}
	return &b, nil
}

func (r *boardRepo) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]*models.Board, error) {
	query := `SELECT id, workspace_id, folder_id, title, description, thumbnail_url, data,
	          width, height, background, is_public, created_by, updated_by, created_at, updated_at
	          FROM boards WHERE workspace_id = $1
	          ORDER BY updated_at DESC`
	rows, err := r.pool.Query(ctx, query, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("list boards by workspace: %w", err)
	}
	defer rows.Close()

	var result []*models.Board
	for rows.Next() {
		var b models.Board
		if err := rows.Scan(
			&b.ID, &b.WorkspaceID, &b.FolderID, &b.Title, &b.Description, &b.ThumbnailURL,
			&b.Data, &b.Width, &b.Height, &b.Background, &b.IsPublic,
			&b.CreatedBy, &b.UpdatedBy, &b.CreatedAt, &b.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan board: %w", err)
		}
		result = append(result, &b)
	}
	return result, rows.Err()
}

func (r *boardRepo) ListByFolder(ctx context.Context, folderID uuid.UUID) ([]*models.Board, error) {
	query := `SELECT id, workspace_id, folder_id, title, description, thumbnail_url, data,
	          width, height, background, is_public, created_by, updated_by, created_at, updated_at
	          FROM boards WHERE folder_id = $1
	          ORDER BY updated_at DESC`
	rows, err := r.pool.Query(ctx, query, folderID)
	if err != nil {
		return nil, fmt.Errorf("list boards by folder: %w", err)
	}
	defer rows.Close()

	var result []*models.Board
	for rows.Next() {
		var b models.Board
		if err := rows.Scan(
			&b.ID, &b.WorkspaceID, &b.FolderID, &b.Title, &b.Description, &b.ThumbnailURL,
			&b.Data, &b.Width, &b.Height, &b.Background, &b.IsPublic,
			&b.CreatedBy, &b.UpdatedBy, &b.CreatedAt, &b.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan board: %w", err)
		}
		result = append(result, &b)
	}
	return result, rows.Err()
}

func (r *boardRepo) Update(ctx context.Context, board *models.Board) error {
	query := `UPDATE boards SET title = $2, description = $3, folder_id = $4, thumbnail_url = $5,
	          data = $6, width = $7, height = $8, background = $9, is_public = $10,
	          updated_by = $11, updated_at = $12
	          WHERE id = $1`
	result, err := r.pool.Exec(ctx, query,
		board.ID, board.Title, board.Description, board.FolderID, board.ThumbnailURL,
		board.Data, board.Width, board.Height, board.Background, board.IsPublic,
		board.UpdatedBy, board.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update board: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *boardRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM boards WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete board: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *boardRepo) UpdateSnapshot(ctx context.Context, id uuid.UUID, data json.RawMessage, updatedBy uuid.UUID) error {
	query := `UPDATE boards SET data = $2, updated_by = $3, updated_at = $4 WHERE id = $1`
	result, err := r.pool.Exec(ctx, query, id, data, updatedBy, time.Now())
	if err != nil {
		return fmt.Errorf("update board snapshot: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ─── BoardHistory Repository ───

type boardHistoryRepo struct {
	pool *pgxpool.Pool
}

func (r *boardHistoryRepo) Create(ctx context.Context, history *models.BoardHistory) error {
	query := `INSERT INTO board_history (id, board_id, user_id, action, snapshot, created_at)
	          VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.pool.Exec(ctx, query,
		history.ID, history.BoardID, history.UserID, history.Action, history.Snapshot, history.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create board history: %w", err)
	}
	return nil
}

func (r *boardHistoryRepo) ListByBoard(ctx context.Context, boardID uuid.UUID, limit, offset int) ([]*models.BoardHistory, error) {
	query := `SELECT bh.id, bh.board_id, bh.user_id, bh.action, bh.snapshot, bh.created_at,
	          u.id, u.email, u.username, u.display_name
	          FROM board_history bh
	          JOIN users u ON bh.user_id = u.id
	          WHERE bh.board_id = $1
	          ORDER BY bh.created_at DESC
	          LIMIT $2 OFFSET $3`
	rows, err := r.pool.Query(ctx, query, boardID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list board history: %w", err)
	}
	defer rows.Close()

	var result []*models.BoardHistory
	for rows.Next() {
		var h models.BoardHistory
		var userEmail, userUsername string
		var userDisplayName *string
		var userID uuid.UUID
		if err := rows.Scan(
			&h.ID, &h.BoardID, &h.UserID, &h.Action, &h.Snapshot, &h.CreatedAt,
			&userID, &userEmail, &userUsername, &userDisplayName,
		); err != nil {
			return nil, fmt.Errorf("scan board history: %w", err)
		}
		h.User = &models.User{
			ID: userID, Email: userEmail, Username: userUsername, DisplayName: userDisplayName,
		}
		result = append(result, &h)
	}
	return result, rows.Err()
}

func (r *boardHistoryRepo) GetByRevision(ctx context.Context, boardID uuid.UUID, revision int) (*models.BoardHistory, error) {
	var h models.BoardHistory
	query := `SELECT id, board_id, user_id, action, snapshot, created_at
	          FROM board_history
	          WHERE board_id = $1
	          ORDER BY created_at ASC
	          OFFSET $2 LIMIT 1`
	err := r.pool.QueryRow(ctx, query, boardID, revision-1).Scan(
		&h.ID, &h.BoardID, &h.UserID, &h.Action, &h.Snapshot, &h.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get board history by revision: %w", err)
	}
	return &h, nil
}

func (r *boardHistoryRepo) GetLatestRevision(ctx context.Context, boardID uuid.UUID) (*models.BoardHistory, error) {
	var h models.BoardHistory
	query := `SELECT id, board_id, user_id, action, snapshot, created_at
	          FROM board_history WHERE board_id = $1
	          ORDER BY created_at DESC LIMIT 1`
	err := r.pool.QueryRow(ctx, query, boardID).Scan(
		&h.ID, &h.BoardID, &h.UserID, &h.Action, &h.Snapshot, &h.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get latest revision: %w", err)
	}
	return &h, nil
}

// GetByBoardAndRevision returns a specific revision of a board's history.
// It uses ROW_NUMBER() to find the exact revision number within the board's history.
func (r *boardHistoryRepo) GetByBoardAndRevision(ctx context.Context, boardID uuid.UUID, revision int) (*models.BoardHistory, error) {
	var h models.BoardHistory
	query := `SELECT id, board_id, user_id, action, snapshot, created_at
	          FROM (
	              SELECT *, ROW_NUMBER() OVER (ORDER BY created_at ASC) AS rn
	              FROM board_history
	              WHERE board_id = $1
	          ) sub
	          WHERE sub.rn = $2`
	err := r.pool.QueryRow(ctx, query, boardID, revision).Scan(
		&h.ID, &h.BoardID, &h.UserID, &h.Action, &h.Snapshot, &h.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get board history by board and revision: %w", err)
	}
	return &h, nil
}

// ─── BoardPermission Repository ───

type boardPermissionRepo struct {
	pool *pgxpool.Pool
}

func (r *boardPermissionRepo) Set(ctx context.Context, perm *models.BoardPermission) error {
	query := `INSERT INTO board_permissions (id, board_id, user_id, role_id, granted_by, granted_at)
	          VALUES ($1, $2, $3, $4, $5, $6)
	          ON CONFLICT (board_id, user_id) DO UPDATE SET role_id = $4, granted_by = $5, granted_at = $6`
	_, err := r.pool.Exec(ctx, query,
		perm.ID, perm.BoardID, perm.UserID, perm.RoleID, perm.GrantedBy, perm.GrantedAt,
	)
	if err != nil {
		return fmt.Errorf("set board permission: %w", err)
	}
	return nil
}

func (r *boardPermissionRepo) GetByBoardAndUser(ctx context.Context, boardID, userID uuid.UUID) (*models.BoardPermission, error) {
	var p models.BoardPermission
	query := `SELECT bp.id, bp.board_id, bp.user_id, bp.role_id, bp.granted_by, bp.granted_at,
	          r.id, r.name, r.description, r.created_at,
	          u.id, u.email, u.username, u.display_name
	          FROM board_permissions bp
	          JOIN roles r ON bp.role_id = r.id
	          JOIN users u ON bp.user_id = u.id
	          WHERE bp.board_id = $1 AND bp.user_id = $2`
	err := r.pool.QueryRow(ctx, query, boardID, userID).Scan(
		&p.ID, &p.BoardID, &p.UserID, &p.RoleID, &p.GrantedBy, &p.GrantedAt,
		&p.Role.ID, &p.Role.Name, &p.Role.Description, &p.Role.CreatedAt,
		&p.User.ID, &p.User.Email, &p.User.Username, &p.User.DisplayName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get board permission: %w", err)
	}
	return &p, nil
}

func (r *boardPermissionRepo) ListByBoard(ctx context.Context, boardID uuid.UUID) ([]*models.BoardPermission, error) {
	query := `SELECT bp.id, bp.board_id, bp.user_id, bp.role_id, bp.granted_by, bp.granted_at,
	          r.id, r.name, r.description, r.created_at,
	          u.id, u.email, u.username, u.display_name
	          FROM board_permissions bp
	          JOIN roles r ON bp.role_id = r.id
	          JOIN users u ON bp.user_id = u.id
	          WHERE bp.board_id = $1`
	rows, err := r.pool.Query(ctx, query, boardID)
	if err != nil {
		return nil, fmt.Errorf("list board permissions: %w", err)
	}
	defer rows.Close()

	var result []*models.BoardPermission
	for rows.Next() {
		var p models.BoardPermission
		if err := rows.Scan(
			&p.ID, &p.BoardID, &p.UserID, &p.RoleID, &p.GrantedBy, &p.GrantedAt,
			&p.Role.ID, &p.Role.Name, &p.Role.Description, &p.Role.CreatedAt,
			&p.User.ID, &p.User.Email, &p.User.Username, &p.User.DisplayName,
		); err != nil {
			return nil, fmt.Errorf("scan board permission: %w", err)
		}
		result = append(result, &p)
	}
	return result, rows.Err()
}

func (r *boardPermissionRepo) Delete(ctx context.Context, boardID, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM board_permissions WHERE board_id = $1 AND user_id = $2`, boardID, userID)
	if err != nil {
		return fmt.Errorf("delete board permission: %w", err)
	}
	return nil
}

// ─── Session Repository ───

type sessionRepo struct {
	pool *pgxpool.Pool
}

func (r *sessionRepo) Create(ctx context.Context, session *models.Session) error {
	query := `INSERT INTO sessions (id, user_id, refresh_token, user_agent, ip_address, expires_at, created_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.pool.Exec(ctx, query,
		session.ID, session.UserID, session.RefreshToken, session.UserAgent,
		session.IPAddress, session.ExpiresAt, session.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

func (r *sessionRepo) GetByRefreshToken(ctx context.Context, refreshToken string) (*models.Session, error) {
	var s models.Session
	query := `SELECT id, user_id, refresh_token, user_agent, ip_address, expires_at, created_at
	          FROM sessions WHERE refresh_token = $1`
	err := r.pool.QueryRow(ctx, query, refreshToken).Scan(
		&s.ID, &s.UserID, &s.RefreshToken, &s.UserAgent, &s.IPAddress, &s.ExpiresAt, &s.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}
	return &s, nil
}

func (r *sessionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (r *sessionRepo) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
	if err != nil {
		return fmt.Errorf("delete sessions by user: %w", err)
	}
	return nil
}

// ─── Invitation Repository ───

type invitationRepo struct {
	pool *pgxpool.Pool
}

func (r *invitationRepo) Create(ctx context.Context, inv *models.Invitation) error {
	query := `INSERT INTO invitations (id, workspace_id, email, role_id, token, invited_by, expires_at, created_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.pool.Exec(ctx, query,
		inv.ID, inv.WorkspaceID, inv.Email, inv.RoleID, inv.Token, inv.InvitedBy, inv.ExpiresAt, inv.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create invitation: %w", err)
	}
	return nil
}

func (r *invitationRepo) GetByToken(ctx context.Context, token string) (*models.Invitation, error) {
	var inv models.Invitation
	query := `SELECT id, workspace_id, email, role_id, token, invited_by, accepted_at, expires_at, created_at
	          FROM invitations WHERE token = $1`
	err := r.pool.QueryRow(ctx, query, token).Scan(
		&inv.ID, &inv.WorkspaceID, &inv.Email, &inv.RoleID, &inv.Token,
		&inv.InvitedBy, &inv.AcceptedAt, &inv.ExpiresAt, &inv.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get invitation by token: %w", err)
	}
	return &inv, nil
}

func (r *invitationRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Invitation, error) {
	var inv models.Invitation
	query := `SELECT id, workspace_id, email, role_id, token, invited_by, accepted_at, expires_at, created_at
	          FROM invitations WHERE id = $1`
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&inv.ID, &inv.WorkspaceID, &inv.Email, &inv.RoleID, &inv.Token,
		&inv.InvitedBy, &inv.AcceptedAt, &inv.ExpiresAt, &inv.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get invitation by id: %w", err)
	}
	return &inv, nil
}

func (r *invitationRepo) Accept(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	now := time.Now()
	query := `UPDATE invitations SET accepted_at = $3 WHERE id = $1 AND accepted_at IS NULL`
	result, err := r.pool.Exec(ctx, query, id, userID, now)
	if err != nil {
		return fmt.Errorf("accept invitation: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *invitationRepo) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]*models.Invitation, error) {
	query := `SELECT id, workspace_id, email, role_id, token, invited_by, accepted_at, expires_at, created_at
	          FROM invitations WHERE workspace_id = $1
	          ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, query, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("list invitations: %w", err)
	}
	defer rows.Close()

	var result []*models.Invitation
	for rows.Next() {
		var inv models.Invitation
		if err := rows.Scan(
			&inv.ID, &inv.WorkspaceID, &inv.Email, &inv.RoleID, &inv.Token,
			&inv.InvitedBy, &inv.AcceptedAt, &inv.ExpiresAt, &inv.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan invitation: %w", err)
		}
		result = append(result, &inv)
	}
	return result, rows.Err()
}

func (r *invitationRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM invitations WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete invitation: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ─── BoardShareLink Repository ───

type boardShareLinkRepo struct {
	pool *pgxpool.Pool
}

func (r *boardShareLinkRepo) Create(ctx context.Context, link *models.BoardShareLink) error {
	query := `INSERT INTO board_share_links (id, board_id, token, permission, password, expires_at, created_by, created_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.pool.Exec(ctx, query,
		link.ID, link.BoardID, link.Token, link.Permission, link.Password, link.ExpiresAt, link.CreatedBy, link.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create board share link: %w", err)
	}
	return nil
}

func (r *boardShareLinkRepo) GetByToken(ctx context.Context, token string) (*models.BoardShareLink, error) {
	var link models.BoardShareLink
	query := `SELECT id, board_id, token, permission, password, expires_at, created_by, created_at
	          FROM board_share_links WHERE token = $1`
	err := r.pool.QueryRow(ctx, query, token).Scan(
		&link.ID, &link.BoardID, &link.Token, &link.Permission, &link.Password, &link.ExpiresAt, &link.CreatedBy, &link.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get board share link by token: %w", err)
	}
	return &link, nil
}

func (r *boardShareLinkRepo) ListByBoard(ctx context.Context, boardID uuid.UUID) ([]*models.BoardShareLink, error) {
	query := `SELECT id, board_id, token, permission, password, expires_at, created_by, created_at
	          FROM board_share_links WHERE board_id = $1
	          ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, query, boardID)
	if err != nil {
		return nil, fmt.Errorf("list board share links: %w", err)
	}
	defer rows.Close()

	var result []*models.BoardShareLink
	for rows.Next() {
		var link models.BoardShareLink
		if err := rows.Scan(
			&link.ID, &link.BoardID, &link.Token, &link.Permission, &link.Password, &link.ExpiresAt, &link.CreatedBy, &link.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan board share link: %w", err)
		}
		result = append(result, &link)
	}
	return result, rows.Err()
}

func (r *boardShareLinkRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM board_share_links WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete board share link: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ─── BoardTemplate Repository ───

type boardTemplateRepo struct {
	pool *pgxpool.Pool
}

func (r *boardTemplateRepo) Create(ctx context.Context, template *models.BoardTemplate) error {
	query := `INSERT INTO board_templates (id, name, description, category, thumbnail, data, is_system, created_by, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.pool.Exec(ctx, query,
		template.ID, template.Name, template.Description, template.Category, template.Thumbnail,
		template.Data, template.IsSystem, template.CreatedBy, template.CreatedAt, template.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create board template: %w", err)
	}
	return nil
}

func (r *boardTemplateRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.BoardTemplate, error) {
	var t models.BoardTemplate
	query := `SELECT id, name, description, category, thumbnail, data, is_system, created_by, created_at, updated_at
	          FROM board_templates WHERE id = $1`
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&t.ID, &t.Name, &t.Description, &t.Category, &t.Thumbnail,
		&t.Data, &t.IsSystem, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get board template: %w", err)
	}
	return &t, nil
}

func (r *boardTemplateRepo) List(ctx context.Context, category *string) ([]*models.BoardTemplate, error) {
	var query string
	var rows pgx.Rows
	var err error

	if category != nil && *category != "" {
		query = `SELECT id, name, description, category, thumbnail, data, is_system, created_by, created_at, updated_at
		         FROM board_templates WHERE category = $1 OR is_system = true
		         ORDER BY is_system DESC, name ASC`
		rows, err = r.pool.Query(ctx, query, *category)
	} else {
		query = `SELECT id, name, description, category, thumbnail, data, is_system, created_by, created_at, updated_at
		         FROM board_templates ORDER BY is_system DESC, name ASC`
		rows, err = r.pool.Query(ctx, query)
	}

	if err != nil {
		return nil, fmt.Errorf("list board templates: %w", err)
	}
	defer rows.Close()

	var result []*models.BoardTemplate
	for rows.Next() {
		var t models.BoardTemplate
		if err := rows.Scan(
			&t.ID, &t.Name, &t.Description, &t.Category, &t.Thumbnail,
			&t.Data, &t.IsSystem, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan board template: %w", err)
		}
		result = append(result, &t)
	}
	return result, rows.Err()
}

func (r *boardTemplateRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM board_templates WHERE id = $1 AND is_system = false`, id)
	if err != nil {
		return fmt.Errorf("delete board template: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ─── BoardComment Repository ───

type boardCommentRepo struct {
	pool *pgxpool.Pool
}

func (r *boardCommentRepo) Create(ctx context.Context, comment *models.BoardComment) error {
	query := `INSERT INTO board_comments (id, board_id, shape_id, user_id, parent_id, content, resolved, position_x, position_y, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := r.pool.Exec(ctx, query,
		comment.ID, comment.BoardID, comment.ShapeID, comment.UserID, comment.ParentID,
		comment.Content, comment.Resolved, comment.PositionX, comment.PositionY,
		comment.CreatedAt, comment.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create board comment: %w", err)
	}
	return nil
}

func (r *boardCommentRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.BoardComment, error) {
	var c models.BoardComment
	query := `SELECT id, board_id, shape_id, user_id, parent_id, content, resolved, position_x, position_y, created_at, updated_at
	          FROM board_comments WHERE id = $1`
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.BoardID, &c.ShapeID, &c.UserID, &c.ParentID,
		&c.Content, &c.Resolved, &c.PositionX, &c.PositionY,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get board comment: %w", err)
	}
	return &c, nil
}

func (r *boardCommentRepo) ListByBoard(ctx context.Context, boardID uuid.UUID) ([]*models.BoardComment, error) {
	query := `SELECT c.id, c.board_id, c.shape_id, c.user_id, c.parent_id, c.content, c.resolved, c.position_x, c.position_y, c.created_at, c.updated_at,
	          u.id, u.email, u.username, u.display_name, u.avatar_url
	          FROM board_comments c
	          JOIN users u ON c.user_id = u.id
	          WHERE c.board_id = $1
	          ORDER BY c.created_at ASC`
	rows, err := r.pool.Query(ctx, query, boardID)
	if err != nil {
		return nil, fmt.Errorf("list board comments: %w", err)
	}
	defer rows.Close()

	var result []*models.BoardComment
	for rows.Next() {
		var c models.BoardComment
		var userID uuid.UUID
		var userEmail, userUsername string
		var userDisplayName, userAvatar *string
		if err := rows.Scan(
			&c.ID, &c.BoardID, &c.ShapeID, &c.UserID, &c.ParentID,
			&c.Content, &c.Resolved, &c.PositionX, &c.PositionY,
			&c.CreatedAt, &c.UpdatedAt,
			&userID, &userEmail, &userUsername, &userDisplayName, &userAvatar,
		); err != nil {
			return nil, fmt.Errorf("scan board comment: %w", err)
		}
		c.User = &models.User{ID: userID, Email: userEmail, Username: userUsername, DisplayName: userDisplayName, AvatarURL: userAvatar}
		result = append(result, &c)
	}
	return result, rows.Err()
}

func (r *boardCommentRepo) ListByShape(ctx context.Context, boardID uuid.UUID, shapeID string) ([]*models.BoardComment, error) {
	query := `SELECT c.id, c.board_id, c.shape_id, c.user_id, c.parent_id, c.content, c.resolved, c.position_x, c.position_y, c.created_at, c.updated_at,
	          u.id, u.email, u.username, u.display_name, u.avatar_url
	          FROM board_comments c
	          JOIN users u ON c.user_id = u.id
	          WHERE c.board_id = $1 AND c.shape_id = $2
	          ORDER BY c.created_at ASC`
	rows, err := r.pool.Query(ctx, query, boardID, shapeID)
	if err != nil {
		return nil, fmt.Errorf("list board comments by shape: %w", err)
	}
	defer rows.Close()

	var result []*models.BoardComment
	for rows.Next() {
		var c models.BoardComment
		var userID uuid.UUID
		var userEmail, userUsername string
		var userDisplayName, userAvatar *string
		if err := rows.Scan(
			&c.ID, &c.BoardID, &c.ShapeID, &c.UserID, &c.ParentID,
			&c.Content, &c.Resolved, &c.PositionX, &c.PositionY,
			&c.CreatedAt, &c.UpdatedAt,
			&userID, &userEmail, &userUsername, &userDisplayName, &userAvatar,
		); err != nil {
			return nil, fmt.Errorf("scan board comment: %w", err)
		}
		c.User = &models.User{ID: userID, Email: userEmail, Username: userUsername, DisplayName: userDisplayName, AvatarURL: userAvatar}
		result = append(result, &c)
	}
	return result, rows.Err()
}

func (r *boardCommentRepo) Update(ctx context.Context, comment *models.BoardComment) error {
	query := `UPDATE board_comments SET content = $2, resolved = $3, updated_at = $4 WHERE id = $1`
	result, err := r.pool.Exec(ctx, query, comment.ID, comment.Content, comment.Resolved, comment.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update board comment: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *boardCommentRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM board_comments WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete board comment: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ─── ChatMessage Repository ───

type chatMessageRepo struct {
	pool *pgxpool.Pool
}

func (r *chatMessageRepo) Create(ctx context.Context, msg *models.ChatMessage) error {
	query := `INSERT INTO board_chat_messages (id, board_id, user_id, content, created_at)
	          VALUES ($1, $2, $3, $4, $5)`
	_, err := r.pool.Exec(ctx, query, msg.ID, msg.BoardID, msg.UserID, msg.Content, msg.CreatedAt)
	if err != nil {
		return fmt.Errorf("create chat message: %w", err)
	}
	return nil
}

func (r *chatMessageRepo) ListByBoard(ctx context.Context, boardID uuid.UUID, limit, offset int) ([]*models.ChatMessage, error) {
	query := `SELECT m.id, m.board_id, m.user_id, m.content, m.created_at,
	          u.id, u.email, u.username, u.display_name, u.avatar_url
	          FROM board_chat_messages m
	          JOIN users u ON m.user_id = u.id
	          WHERE m.board_id = $1
	          ORDER BY m.created_at ASC
	          LIMIT $2 OFFSET $3`
	rows, err := r.pool.Query(ctx, query, boardID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list chat messages: %w", err)
	}
	defer rows.Close()

	var result []*models.ChatMessage
	for rows.Next() {
		var m models.ChatMessage
		var userID uuid.UUID
		var userEmail, userUsername string
		var userDisplayName, userAvatar *string
		if err := rows.Scan(
			&m.ID, &m.BoardID, &m.UserID, &m.Content, &m.CreatedAt,
			&userID, &userEmail, &userUsername, &userDisplayName, &userAvatar,
		); err != nil {
			return nil, fmt.Errorf("scan chat message: %w", err)
		}
		m.User = &models.User{ID: userID, Email: userEmail, Username: userUsername, DisplayName: userDisplayName, AvatarURL: userAvatar}
		result = append(result, &m)
	}
	return result, rows.Err()
}

// ─── Notification Repository ───

type notificationRepo struct {
	pool *pgxpool.Pool
}

func (r *notificationRepo) Create(ctx context.Context, notification *models.Notification) error {
	query := `INSERT INTO notifications (id, user_id, type, title, body, link, read, created_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.pool.Exec(ctx, query,
		notification.ID, notification.UserID, notification.Type, notification.Title,
		notification.Body, notification.Link, notification.Read, notification.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create notification: %w", err)
	}
	return nil
}

func (r *notificationRepo) ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.Notification, error) {
	query := `SELECT id, user_id, type, title, body, link, read, created_at
	          FROM notifications WHERE user_id = $1
	          ORDER BY created_at DESC
	          LIMIT $2 OFFSET $3`
	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()

	var result []*models.Notification
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Body, &n.Link, &n.Read, &n.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan notification: %w", err)
		}
		result = append(result, &n)
	}
	return result, rows.Err()
}

func (r *notificationRepo) GetUnreadCount(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND read = false`, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("get unread count: %w", err)
	}
	return count, nil
}

func (r *notificationRepo) MarkRead(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `UPDATE notifications SET read = true WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("mark notification read: %w", err)
	}
	return nil
}

func (r *notificationRepo) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `UPDATE notifications SET read = true WHERE user_id = $1 AND read = false`, userID)
	if err != nil {
		return fmt.Errorf("mark all notifications read: %w", err)
	}
	return nil
}

func (r *notificationRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM notifications WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete notification: %w", err)
	}
	return nil
}

// ─── MiroImport Repository ───

type miroImportRepo struct {
	pool *pgxpool.Pool
}

func (r *miroImportRepo) Create(ctx context.Context, imp *models.MiroImport) error {
	query := `INSERT INTO miro_imports (id, board_id, user_id, source, miro_board_id, miro_board_name, items_total, items_imported, status, error, created_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := r.pool.Exec(ctx, query,
		imp.ID, imp.BoardID, imp.UserID, imp.Source, imp.MiroBoardID, imp.MiroBoardName,
		imp.ItemsTotal, imp.ItemsImported, imp.Status, imp.Error, imp.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create miro import: %w", err)
	}
	return nil
}

func (r *miroImportRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.MiroImport, error) {
	var imp models.MiroImport
	query := `SELECT id, board_id, user_id, source, miro_board_id, miro_board_name, items_total, items_imported, status, error, created_at
	          FROM miro_imports WHERE id = $1`
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&imp.ID, &imp.BoardID, &imp.UserID, &imp.Source, &imp.MiroBoardID, &imp.MiroBoardName,
		&imp.ItemsTotal, &imp.ItemsImported, &imp.Status, &imp.Error, &imp.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get miro import: %w", err)
	}
	return &imp, nil
}

func (r *miroImportRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]*models.MiroImport, error) {
	query := `SELECT id, board_id, user_id, source, miro_board_id, miro_board_name, items_total, items_imported, status, error, created_at
	          FROM miro_imports WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list miro imports: %w", err)
	}
	defer rows.Close()

	var result []*models.MiroImport
	for rows.Next() {
		var imp models.MiroImport
		if err := rows.Scan(
			&imp.ID, &imp.BoardID, &imp.UserID, &imp.Source, &imp.MiroBoardID, &imp.MiroBoardName,
			&imp.ItemsTotal, &imp.ItemsImported, &imp.Status, &imp.Error, &imp.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan miro import: %w", err)
		}
		result = append(result, &imp)
	}
	return result, rows.Err()
}

func (r *miroImportRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string, itemsImported int, errMsg *string) error {
	_, err := r.pool.Exec(ctx, `UPDATE miro_imports SET status = $2, items_imported = $3, error = $4 WHERE id = $1`,
		id, status, itemsImported, errMsg,
	)
	if err != nil {
		return fmt.Errorf("update miro import status: %w", err)
	}
	return nil
}

// ─── Additional User Repository Methods ───

func (r *userRepo) GetByIDWithRole(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return r.GetByID(ctx, id)
}

func (r *userRepo) UpdateRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET role_id = $2, updated_at = now() WHERE id = $1`, userID, roleID)
	if err != nil {
		return fmt.Errorf("update user role: %w", err)
	}
	return nil
}

func (r *userRepo) UpdateActive(ctx context.Context, userID uuid.UUID, isActive bool) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET is_active = $2, updated_at = now() WHERE id = $1`, userID, isActive)
	if err != nil {
		return fmt.Errorf("update user active: %w", err)
	}
	return nil
}

func (r *userRepo) ResetPassword(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1`, userID, passwordHash)
	if err != nil {
		return fmt.Errorf("reset user password: %w", err)
	}
	return nil
}

func (r *userRepo) CountActive(ctx context.Context) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE is_active = true`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count active users: %w", err)
	}
	return count, nil
}

func (r *userRepo) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return count, nil
}

// ─── Workspace Count ───

func (r *workspaceRepo) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM workspaces`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count workspaces: %w", err)
	}
	return count, nil
}

// ─── Board Count ───

func (r *boardRepo) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM boards`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count boards: %w", err)
	}
	return count, nil
}

// ─── SystemSettings Repository ───

type systemSettingsRepo struct {
	pool *pgxpool.Pool
}

func (r *systemSettingsRepo) Get(ctx context.Context, key string) (string, error) {
	var value string
	err := r.pool.QueryRow(ctx, `SELECT value FROM system_settings WHERE key = $1`, key).Scan(&value)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get system setting: %w", err)
	}
	return value, nil
}

func (r *systemSettingsRepo) Set(ctx context.Context, key, value string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO system_settings (key, value, updated_at) VALUES ($1, $2, now())
		ON CONFLICT (key) DO UPDATE SET value = $2, updated_at = now()
	`, key, value)
	if err != nil {
		return fmt.Errorf("set system setting: %w", err)
	}
	return nil
}

func (r *systemSettingsRepo) GetAll(ctx context.Context) (map[string]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT key, value FROM system_settings`)
	if err != nil {
		return nil, fmt.Errorf("get all system settings: %w", err)
	}
	defer rows.Close()

	result := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, fmt.Errorf("scan system setting: %w", err)
		}
		result[k] = v
	}
	return result, rows.Err()
}
