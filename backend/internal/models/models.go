package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ─── Domain Models ───

// Role represents a user role (admin, editor, viewer).
type Role struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	Description string     `json:"description" db:"description"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

// User represents an application user.
type User struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	Email        string     `json:"email" db:"email"`
	Username     string     `json:"username" db:"username"`
	PasswordHash *string    `json:"-" db:"password_hash"`
	DisplayName  *string    `json:"display_name,omitempty" db:"display_name"`
	AvatarURL    *string    `json:"avatar_url,omitempty" db:"avatar_url"`
	RoleID       uuid.UUID  `json:"role_id" db:"role_id"`
	LDAPDN       *string    `json:"ldap_dn,omitempty" db:"ldap_dn"`
	IsActive     bool       `json:"is_active" db:"is_active"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty" db:"last_login_at"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`

	// 2FA fields (added via migration 000002)
	TotpEnabled   *bool   `json:"totp_enabled,omitempty" db:"totp_enabled"`
	TotpSecret    *string `json:"-" db:"totp_secret"`
	RecoveryCodes *string `json:"-" db:"recovery_codes"`

	// Joined fields (populated by queries, not stored directly)
	Role *Role `json:"role,omitempty" db:"-"`
}

// Workspace represents a collaborative workspace.
type Workspace struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	Description *string    `json:"description,omitempty" db:"description"`
	OwnerID     uuid.UUID  `json:"owner_id" db:"owner_id"`
	IsDefault   bool       `json:"is_default" db:"is_default"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`

	// Joined fields
	Owner *User `json:"owner,omitempty" db:"-"`
}

// WorkspaceMember represents a user's membership in a workspace.
type WorkspaceMember struct {
	ID          uuid.UUID `json:"id" db:"id"`
	WorkspaceID uuid.UUID `json:"workspace_id" db:"workspace_id"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	RoleID      uuid.UUID `json:"role_id" db:"role_id"`
	JoinedAt    time.Time `json:"joined_at" db:"joined_at"`

	// Joined fields
	User *User `json:"user,omitempty" db:"-"`
	Role *Role `json:"role,omitempty" db:"-"`
}

// Folder represents a folder within a workspace for organizing boards.
type Folder struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	WorkspaceID uuid.UUID  `json:"workspace_id" db:"workspace_id"`
	ParentID    *uuid.UUID `json:"parent_id,omitempty" db:"parent_id"`
	Name        string     `json:"name" db:"name"`
	CreatedBy   uuid.UUID  `json:"created_by" db:"created_by"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`

	// Joined fields
	Children []*Folder `json:"children,omitempty" db:"-"`
}

// Board represents a whiteboard canvas.
type Board struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	WorkspaceID  uuid.UUID       `json:"workspace_id" db:"workspace_id"`
	FolderID     *uuid.UUID      `json:"folder_id,omitempty" db:"folder_id"`
	Title        string          `json:"title" db:"title"`
	Description  *string         `json:"description,omitempty" db:"description"`
	ThumbnailURL *string         `json:"thumbnail_url,omitempty" db:"thumbnail_url"`
	Data         json.RawMessage `json:"data" db:"data"`
	Width        int             `json:"width" db:"width"`
	Height       int             `json:"height" db:"height"`
	Background   string          `json:"background" db:"background"`
	IsPublic     bool            `json:"is_public" db:"is_public"`
	CreatedBy    uuid.UUID       `json:"created_by" db:"created_by"`
	UpdatedBy    *uuid.UUID      `json:"updated_by,omitempty" db:"updated_by"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updated_at"`

	// Joined fields
	Creator *User `json:"creator,omitempty" db:"-"`
	Updater *User `json:"updater,omitempty" db:"-"`
}

// BoardPermission represents a user's permission on a specific board.
type BoardPermission struct {
	ID        uuid.UUID `json:"id" db:"id"`
	BoardID   uuid.UUID `json:"board_id" db:"board_id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	RoleID    uuid.UUID `json:"role_id" db:"role_id"`
	GrantedBy uuid.UUID `json:"granted_by" db:"granted_by"`
	GrantedAt time.Time `json:"granted_at" db:"granted_at"`

	// Joined fields
	User *User `json:"user,omitempty" db:"-"`
	Role *Role `json:"role,omitempty" db:"-"`
}

// BoardHistory represents a snapshot/action in the board's edit history.
type BoardHistory struct {
	ID        uuid.UUID       `json:"id" db:"id"`
	BoardID   uuid.UUID       `json:"board_id" db:"board_id"`
	UserID    uuid.UUID       `json:"user_id" db:"user_id"`
	Action    string          `json:"action" db:"action"`
	Snapshot  json.RawMessage `json:"snapshot,omitempty" db:"snapshot"`
	CreatedAt time.Time       `json:"created_at" db:"created_at"`

	// Joined fields
	User *User `json:"user,omitempty" db:"-"`
}

// Session represents a user's refresh token session.
type Session struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	UserID       uuid.UUID  `json:"user_id" db:"user_id"`
	RefreshToken string     `json:"-" db:"refresh_token"`
	UserAgent    *string    `json:"user_agent,omitempty" db:"user_agent"`
	IPAddress    *string    `json:"ip_address,omitempty" db:"ip_address"`
	ExpiresAt    time.Time  `json:"expires_at" db:"expires_at"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
}

// Invitation represents a workspace invitation sent via email.
type Invitation struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	WorkspaceID  uuid.UUID  `json:"workspace_id" db:"workspace_id"`
	Email        string     `json:"email" db:"email"`
	RoleID       uuid.UUID  `json:"role_id" db:"role_id"`
	Token        string     `json:"-" db:"token"`
	InvitedBy    uuid.UUID  `json:"invited_by" db:"invited_by"`
	AcceptedAt   *time.Time `json:"accepted_at,omitempty" db:"accepted_at"`
	ExpiresAt    time.Time  `json:"expires_at" db:"expires_at"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`

	// Joined fields
	Workspace *Workspace `json:"workspace,omitempty" db:"-"`
	Role      *Role      `json:"role,omitempty" db:"-"`
	Inviter   *User      `json:"inviter,omitempty" db:"-"`
}

// ─── Auth DTOs ───

// RegisterRequest is the payload for user registration.
type RegisterRequest struct {
	Email       string `json:"email" binding:"required,email"`
	Username    string `json:"username" binding:"required,min=3,max=100"`
	Password    string `json:"password" binding:"required,min=8"`
	DisplayName string `json:"display_name,omitempty"`
}

// LoginRequest is the payload for user login.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LDAPLoginRequest is the payload for LDAP-based login.
type LDAPLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login2FARequest is the payload for verifying 2FA after initial login.
type Login2FARequest struct {
	TempToken string `json:"tempToken" binding:"required"`
	Code      string `json:"code" binding:"required"`
}

// RefreshRequest is the payload for refreshing an access token.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// AuthResponse is returned after successful login or registration.
type AuthResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	User         UserDTO   `json:"user"`
}

// ─── User DTOs ───

// UserDTO is the public representation of a user (no sensitive fields).
type UserDTO struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	Username    string     `json:"username"`
	DisplayName *string    `json:"display_name,omitempty"`
	AvatarURL   *string    `json:"avatar_url,omitempty"`
	Role        string     `json:"role"`
	IsActive    bool       `json:"is_active"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// UpdateProfileRequest is the payload for updating a user's profile.
type UpdateProfileRequest struct {
	DisplayName *string `json:"display_name,omitempty"`
	AvatarURL   *string `json:"avatar_url,omitempty"`
}

// ChangePasswordRequest is the payload for changing a user's password.
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required,min=8"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

// AdminUpdateUserRequest is the payload for updating a user by admin.
type AdminUpdateUserRequest struct {
	Role        *string `json:"role,omitempty" binding:"omitempty,oneof=admin editor viewer"`
	IsActive    *bool   `json:"is_active,omitempty"`
	DisplayName *string `json:"display_name,omitempty"`
}

// AdminResetPasswordRequest is the payload for resetting a user's password.
type AdminResetPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// AdminUserDTO is the response for admin user listing.
type AdminUserDTO struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	Username    string     `json:"username"`
	DisplayName *string    `json:"display_name,omitempty"`
	AvatarURL   *string    `json:"avatar_url,omitempty"`
	Role        string     `json:"role"`
	IsActive    bool       `json:"is_active"`
	TOTPEnabled bool       `json:"totp_enabled"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// SMTPSettings represents the SMTP configuration.
type SMTPSettings struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password,omitempty"` // masked on read, plain on write
	From     string `json:"from"`
	UseTLS   bool   `json:"use_tls"`
}

// UpdateSMTPSettingsRequest is the payload for updating SMTP settings.
type UpdateSMTPSettingsRequest struct {
	Host     string `json:"host" binding:"required"`
	Port     int    `json:"port" binding:"required,min=1,max=65535"`
	User     string `json:"user"`
	Password string `json:"password"`
	From     string `json:"from" binding:"required,email"`
	UseTLS   bool   `json:"use_tls"`
}

// TestEmailRequest is the payload for sending a test email.
type TestEmailRequest struct {
	To string `json:"to" binding:"required,email"`
}

// AdminStatsDTO holds dashboard statistics.
type AdminStatsDTO struct {
	TotalUsers      int64 `json:"total_users"`
	ActiveUsers     int64 `json:"active_users"`
	TotalWorkspaces int64 `json:"total_workspaces"`
	TotalBoards     int64 `json:"total_boards"`
	TotalComments   int64 `json:"total_comments"`
}

// ─── Workspace DTOs ───

// CreateWorkspaceRequest is the payload for creating a workspace.
type CreateWorkspaceRequest struct {
	Name        string  `json:"name" binding:"required,min=1,max=255"`
	Description *string `json:"description,omitempty"`
}

// UpdateWorkspaceRequest is the payload for updating a workspace.
type UpdateWorkspaceRequest struct {
	Name        *string `json:"name,omitempty" binding:"omitempty,min=1,max=255"`
	Description *string `json:"description,omitempty"`
}

// WorkspaceDTO is the response representation of a workspace.
type WorkspaceDTO struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description,omitempty"`
	OwnerID     uuid.UUID  `json:"owner_id"`
	IsDefault   bool       `json:"is_default"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	MemberCount int        `json:"member_count,omitempty"`
}

// AddWorkspaceMemberRequest is the payload for adding a member to a workspace.
type AddWorkspaceMemberRequest struct {
	UserID uuid.UUID `json:"user_id" binding:"required"`
	RoleID uuid.UUID `json:"role_id" binding:"required"`
}

// UpdateWorkspaceMemberRequest is the payload for updating a member's role.
type UpdateWorkspaceMemberRequest struct {
	RoleID uuid.UUID `json:"role_id" binding:"required"`
}

// ─── Folder DTOs ───

// CreateFolderRequest is the payload for creating a folder.
type CreateFolderRequest struct {
	WorkspaceID uuid.UUID  `json:"workspace_id"`
	Name        string     `json:"name" binding:"required,min=1,max=255"`
	ParentID    *uuid.UUID `json:"parent_id,omitempty"`
}

// UpdateFolderRequest is the payload for updating a folder.
type UpdateFolderRequest struct {
	Name     *string    `json:"name,omitempty" binding:"omitempty,min=1,max=255"`
	ParentID *uuid.UUID `json:"parent_id,omitempty"`
}

// FolderDTO is the response representation of a folder.
type FolderDTO struct {
	ID          uuid.UUID   `json:"id"`
	WorkspaceID uuid.UUID   `json:"workspace_id"`
	ParentID    *uuid.UUID  `json:"parent_id,omitempty"`
	Name        string      `json:"name"`
	CreatedBy   uuid.UUID   `json:"created_by"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	Children    []*FolderDTO `json:"children,omitempty"`
}

// ─── Board DTOs ───

// CreateBoardRequest is the payload for creating a board.
type CreateBoardRequest struct {
	WorkspaceID uuid.UUID       `json:"workspace_id"`
	Title       string          `json:"title" binding:"required,min=1,max=255"`
	Description *string         `json:"description,omitempty"`
	FolderID    *uuid.UUID      `json:"folder_id,omitempty"`
	Width       *int            `json:"width,omitempty"`
	Height      *int            `json:"height,omitempty"`
	Background  *string         `json:"background,omitempty"`
	Data        json.RawMessage `json:"data,omitempty"`
}

// UpdateBoardRequest is the payload for updating a board.
type UpdateBoardRequest struct {
	Title       *string         `json:"title,omitempty" binding:"omitempty,min=1,max=255"`
	Description *string         `json:"description,omitempty"`
	FolderID    *uuid.UUID      `json:"folder_id,omitempty"`
	Width       *int            `json:"width,omitempty"`
	Height      *int            `json:"height,omitempty"`
	Background  *string         `json:"background,omitempty"`
	IsPublic    *bool           `json:"is_public,omitempty"`
	Data        json.RawMessage `json:"data,omitempty"`
}

// BoardDTO is the response representation of a board (without full data).
type BoardDTO struct {
	ID           uuid.UUID       `json:"id"`
	WorkspaceID  uuid.UUID       `json:"workspace_id"`
	FolderID     *uuid.UUID      `json:"folder_id,omitempty"`
	Title        string          `json:"title"`
	Description  *string         `json:"description,omitempty"`
	ThumbnailURL *string         `json:"thumbnail_url,omitempty"`
	Width        int             `json:"width"`
	Height       int             `json:"height"`
	Background   string          `json:"background"`
	IsPublic     bool            `json:"is_public"`
	CreatedBy    uuid.UUID       `json:"created_by"`
	UpdatedBy    *uuid.UUID      `json:"updated_by,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// BoardDetailDTO includes the full board data for canvas rendering.
type BoardDetailDTO struct {
	BoardDTO
	Data json.RawMessage `json:"data"`
}

// ─── Board Permission DTOs ───

// GrantBoardPermissionRequest is the payload for granting board access.
type GrantBoardPermissionRequest struct {
	UserID uuid.UUID `json:"user_id" binding:"required"`
	RoleID uuid.UUID `json:"role_id" binding:"required"`
}

// BoardPermissionDTO is the response representation of a board permission.
type BoardPermissionDTO struct {
	ID        uuid.UUID `json:"id"`
	BoardID   uuid.UUID `json:"board_id"`
	UserID    uuid.UUID `json:"user_id"`
	RoleID    uuid.UUID `json:"role_id"`
	GrantedBy uuid.UUID `json:"granted_by"`
	GrantedAt time.Time `json:"granted_at"`
	UserName  string    `json:"user_name,omitempty"`
	RoleName  string    `json:"role_name,omitempty"`
}

// ─── Board History DTOs ───

// BoardHistoryDTO is the response representation of a board history entry.
type BoardHistoryDTO struct {
	ID        uuid.UUID       `json:"id"`
	BoardID   uuid.UUID       `json:"board_id"`
	UserID    uuid.UUID       `json:"user_id"`
	UserName  string          `json:"user_name,omitempty"`
	Action    string          `json:"action"`
	Snapshot  json.RawMessage `json:"snapshot,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

// ─── Invitation DTOs ───

// CreateInvitationRequest is the payload for creating an invitation.
type CreateInvitationRequest struct {
	Email string     `json:"email" binding:"required,email"`
	RoleID uuid.UUID `json:"role_id" binding:"required"`
}

// InvitationDTO is the response representation of an invitation.
type InvitationDTO struct {
	ID          uuid.UUID  `json:"id"`
	WorkspaceID uuid.UUID  `json:"workspace_id"`
	Email       string     `json:"email"`
	RoleID      uuid.UUID  `json:"role_id"`
	InvitedBy   uuid.UUID  `json:"invited_by"`
	AcceptedAt  *time.Time `json:"accepted_at,omitempty"`
	ExpiresAt   time.Time  `json:"expires_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// AcceptInvitationRequest is the payload for accepting an invitation.
type AcceptInvitationRequest struct {
	Token    string `json:"token" binding:"required"`
	Username string `json:"username" binding:"required,min=3,max=100"`
	Password string `json:"password" binding:"required,min=8"`
}

// ─── Pagination DTOs ───

// PaginationQuery represents common pagination parameters.
type PaginationQuery struct {
	Page     int `form:"page" binding:"omitempty,min=1"`
	PageSize int `form:"page_size" binding:"omitempty,min=1,max=100"`
}

// PaginatedResponse is a generic paginated response wrapper.
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}

// ─── WebSocket DTOs ───

// WSMessage represents a generic WebSocket message.
type WSMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// WSCursorMove represents a cursor position update.
type WSCursorMove struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Color string  `json:"color"`
}

// WSElementUpdate represents a board element change.
type WSElementUpdate struct {
	ElementID string          `json:"element_id"`
	Action    string          `json:"action"` // create, update, delete
	Data      json.RawMessage `json:"data"`
}

// WSUserJoin represents a user joining a board session.
type WSUserJoin struct {
	UserID    uuid.UUID `json:"user_id"`
	Username  string    `json:"username"`
	Color     string    `json:"color"`
}

// WSUserLeave represents a user leaving a board session.
type WSUserLeave struct {
	UserID uuid.UUID `json:"user_id"`
}

// ─── Board Share Link DTOs ───

// BoardShareLink represents a public share link for a board.
type BoardShareLink struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	BoardID     uuid.UUID  `json:"board_id" db:"board_id"`
	Token       string     `json:"token" db:"token"`
	Permission  string     `json:"permission" db:"permission"`
	Password    *string    `json:"-" db:"password"` // never expose in JSON
	HasPassword bool       `json:"has_password" db:"-"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	CreatedBy   uuid.UUID  `json:"created_by" db:"created_by"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

// CreateShareLinkRequest is the payload for creating a share link.
type CreateShareLinkRequest struct {
	Permission string     `json:"permission" binding:"required,oneof=viewer editor"`
	Password   *string    `json:"password,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

// AccessShareLinkRequest is the payload for accessing a board via share link.
type AccessShareLinkRequest struct {
	Password string `json:"password,omitempty"`
}

// ShareLinkDTO is the response representation of a share link.
type ShareLinkDTO struct {
	ID          uuid.UUID  `json:"id"`
	BoardID     uuid.UUID  `json:"board_id"`
	Token       string     `json:"token"`
	Permission  string     `json:"permission"`
	HasPassword bool       `json:"has_password"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedBy   uuid.UUID  `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	URL         string     `json:"url"`
}

// PublicBoardDTO is the response for public board access via share link.
type PublicBoardDTO struct {
	BoardID    uuid.UUID       `json:"board_id"`
	Title      string          `json:"title"`
	Data       json.RawMessage `json:"data"`
	Permission string          `json:"permission"`
	Width      int             `json:"width"`
	Height     int             `json:"height"`
	Background string          `json:"background"`
}

// ─── Board Template DTOs ───

// BoardTemplate represents a reusable board template.
type BoardTemplate struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	Name        string          `json:"name" db:"name"`
	Description *string         `json:"description,omitempty" db:"description"`
	Category    *string         `json:"category,omitempty" db:"category"`
	Thumbnail   *string         `json:"thumbnail,omitempty" db:"thumbnail"`
	Data        json.RawMessage `json:"data" db:"data"`
	IsSystem    bool            `json:"is_system" db:"is_system"`
	CreatedBy   *uuid.UUID      `json:"created_by,omitempty" db:"created_by"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

// CreateTemplateRequest is the payload for creating a board template.
type CreateTemplateRequest struct {
	Name        string          `json:"name" binding:"required,min=1,max=255"`
	Description *string         `json:"description,omitempty"`
	Category    *string         `json:"category,omitempty"`
	Thumbnail   *string         `json:"thumbnail,omitempty"`
	Data        json.RawMessage `json:"data"`
}

// TemplateDTO is the response representation of a board template.
type TemplateDTO struct {
	ID          uuid.UUID       `json:"id"`
	Name        string          `json:"name"`
	Description *string         `json:"description,omitempty"`
	Category    *string         `json:"category,omitempty"`
	Thumbnail   *string         `json:"thumbnail,omitempty"`
	Data        json.RawMessage `json:"data,omitempty"`
	IsSystem    bool            `json:"is_system"`
	CreatedBy   *uuid.UUID      `json:"created_by,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// ─── Board Comment DTOs ───

// BoardComment represents a comment on a board element.
type BoardComment struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	BoardID   uuid.UUID  `json:"board_id" db:"board_id"`
	ShapeID   string     `json:"shape_id" db:"shape_id"`
	UserID    uuid.UUID  `json:"user_id" db:"user_id"`
	ParentID  *uuid.UUID `json:"parent_id,omitempty" db:"parent_id"`
	Content   string     `json:"content" db:"content"`
	Resolved  bool       `json:"resolved" db:"resolved"`
	PositionX *float64   `json:"position_x,omitempty" db:"position_x"`
	PositionY *float64   `json:"position_y,omitempty" db:"position_y"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`

	// Joined fields
	User *User `json:"user,omitempty" db:"-"`
}

// CreateCommentRequest is the payload for creating a comment.
type CreateCommentRequest struct {
	ShapeID   string   `json:"shape_id" binding:"required"`
	ParentID  *string  `json:"parent_id,omitempty"`
	Content   string   `json:"content" binding:"required,min=1"`
	PositionX *float64 `json:"position_x,omitempty"`
	PositionY *float64 `json:"position_y,omitempty"`
}

// UpdateCommentRequest is the payload for updating a comment.
type UpdateCommentRequest struct {
	Content  *string `json:"content,omitempty"`
	Resolved *bool   `json:"resolved,omitempty"`
}

// CommentDTO is the response representation of a board comment.
type CommentDTO struct {
	ID         uuid.UUID     `json:"id"`
	BoardID    uuid.UUID     `json:"board_id"`
	ShapeID    string        `json:"shape_id"`
	UserID     uuid.UUID     `json:"user_id"`
	ParentID   *uuid.UUID    `json:"parent_id,omitempty"`
	Content    string        `json:"content"`
	Resolved   bool          `json:"resolved"`
	PositionX  *float64      `json:"position_x,omitempty"`
	PositionY  *float64      `json:"position_y,omitempty"`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
	UserName   string        `json:"user_name,omitempty"`
	UserAvatar *string       `json:"user_avatar,omitempty"`
	Replies    []*CommentDTO `json:"replies,omitempty"`
}

// ─── Board Chat DTOs ───

// ChatMessage represents a chat message in a board.
type ChatMessage struct {
	ID        uuid.UUID `json:"id" db:"id"`
	BoardID   uuid.UUID `json:"board_id" db:"board_id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	Content   string    `json:"content" db:"content"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`

	// Joined fields
	User *User `json:"user,omitempty" db:"-"`
}

// CreateChatMessageRequest is the payload for creating a chat message.
type CreateChatMessageRequest struct {
	Content string `json:"content" binding:"required,min=1"`
}

// ChatMessageDTO is the response representation of a chat message.
type ChatMessageDTO struct {
	ID         uuid.UUID `json:"id"`
	BoardID    uuid.UUID `json:"board_id"`
	UserID     uuid.UUID `json:"user_id"`
	UserName   string    `json:"user_name"`
	UserAvatar *string   `json:"user_avatar,omitempty"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"created_at"`
}

// ─── Notification DTOs ───

// Notification represents a user notification.
type Notification struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	UserID    uuid.UUID  `json:"user_id" db:"user_id"`
	Type      string     `json:"type" db:"type"`
	Title     string     `json:"title" db:"title"`
	Body      *string    `json:"body,omitempty" db:"body"`
	Link      *string    `json:"link,omitempty" db:"link"`
	Read      bool       `json:"read" db:"read"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

// CreateNotificationRequest is used internally to create notifications.
type CreateNotificationRequest struct {
	UserID uuid.UUID `json:"user_id"`
	Type   string    `json:"type"`
	Title  string    `json:"title"`
	Body   string    `json:"body,omitempty"`
	Link   string    `json:"link,omitempty"`
}

// NotificationDTO is the response representation of a notification.
type NotificationDTO struct {
	ID        uuid.UUID  `json:"id"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	Body      *string    `json:"body,omitempty"`
	Link      *string    `json:"link,omitempty"`
	Read      bool       `json:"read"`
	CreatedAt time.Time  `json:"created_at"`
}

// ─── Miro Import DTOs ───

// MiroImport represents an import operation from Miro.
type MiroImport struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	BoardID       uuid.UUID  `json:"board_id" db:"board_id"`
	UserID        uuid.UUID  `json:"user_id" db:"user_id"`
	Source        string     `json:"source" db:"source"`
	MiroBoardID   *string    `json:"miro_board_id,omitempty" db:"miro_board_id"`
	MiroBoardName *string    `json:"miro_board_name,omitempty" db:"miro_board_name"`
	ItemsTotal    int        `json:"items_total" db:"items_total"`
	ItemsImported int        `json:"items_imported" db:"items_imported"`
	Status        string     `json:"status" db:"status"`
	Error         *string    `json:"error,omitempty" db:"error"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
}

// ImportMiroAPIRequest is the payload for importing via Miro API.
type ImportMiroAPIRequest struct {
	AccessToken string `json:"access_token" binding:"required"`
	MiroBoardID string `json:"miro_board_id" binding:"required"`
}

// MiroImportDTO is the response representation.
type MiroImportDTO struct {
	ID            uuid.UUID  `json:"id"`
	BoardID       uuid.UUID  `json:"board_id"`
	Source        string     `json:"source"`
	MiroBoardID   *string    `json:"miro_board_id,omitempty"`
	MiroBoardName *string    `json:"miro_board_name,omitempty"`
	ItemsTotal    int        `json:"items_total"`
	ItemsImported int        `json:"items_imported"`
	Status        string     `json:"status"`
	Error         *string    `json:"error,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// MiroBoardInfo represents a board listed from Miro API.
type MiroBoardInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	CreatedAt   string `json:"created_at"`
	ModifiedAt  string `json:"modified_at"`
}

// MiroBoardListResponse is the response from Miro API for listing boards.
type MiroBoardListResponse struct {
	Data []MiroBoardInfo `json:"data"`
}

// ─── Generic Response ───

// APIResponse is a standard API response wrapper.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}
