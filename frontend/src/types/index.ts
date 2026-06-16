// ─── User & Auth ───

export interface UserDTO {
  id: string;
  email: string;
  username: string;
  display_name: string | null;
  avatar_url: string | null;
  role: string;
  is_active: boolean;
  last_login_at: string | null;
  created_at: string;
}

export interface AuthResponse {
  access_token: string;
  refresh_token: string;
  expires_at: string;
  user: UserDTO;
}

// ─── Workspace ───

export interface WorkspaceDTO {
  id: string;
  name: string;
  description: string | null;
  owner_id: string;
  is_default: boolean;
  created_at: string;
  updated_at: string;
  member_count?: number;
}

export interface WorkspaceMember {
  id: string;
  workspace_id: string;
  user_id: string;
  role_id: string;
  joined_at: string;
  user?: UserDTO;
  role?: string;
}

// ─── Folder ───

export interface FolderDTO {
  id: string;
  workspace_id: string;
  parent_id: string | null;
  name: string;
  created_by: string;
  created_at: string;
  updated_at: string;
  children?: FolderDTO[];
}

// ─── Board ───

export interface BoardDTO {
  id: string;
  workspace_id: string;
  folder_id: string | null;
  title: string;
  description: string | null;
  thumbnail_url: string | null;
  width: number;
  height: number;
  background: string;
  is_public: boolean;
  created_by: string;
  updated_by: string | null;
  created_at: string;
  updated_at: string;
}

export interface BoardDetailDTO extends BoardDTO {
  data: string;
}

// ─── Board History ───

export interface BoardHistoryDTO {
  id: string;
  board_id: string;
  user_id: string;
  user_name?: string;
  action: string;
  snapshot?: string;
  created_at: string;
}

// ─── Board Permission ───

export interface BoardPermissionDTO {
  id: string;
  board_id: string;
  user_id: string;
  role_id: string;
  granted_by: string;
  granted_at: string;
  user_name?: string;
  role_name?: string;
}

// ─── Invitation ───

export interface InvitationDTO {
  id: string;
  workspace_id: string;
  email: string;
  role_id: string;
  invited_by: string;
  accepted_at: string | null;
  expires_at: string;
  created_at: string;
}

// ─── Request Types ───

export interface RegisterRequest {
  email: string;
  username: string;
  password: string;
  display_name?: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface Login2FARequest {
  temp_token: string;
  code: string;
}

export interface LDAPLoginRequest {
  username: string;
  password: string;
}

export interface ForgotPasswordRequest {
  email: string;
}

export interface ResetPasswordRequest {
  token: string;
  new_password: string;
}

export interface Setup2FAResponse {
  secret: string;
  qrUri: string;
}

export interface Enable2FAResponse {
  recoveryCodes: string[];
}

export interface UpdateProfileRequest {
  display_name?: string;
  avatar_url?: string;
}

export interface ChangePasswordRequest {
  old_password: string;
  new_password: string;
}

export interface CreateWorkspaceRequest {
  name: string;
  description?: string;
}

export interface UpdateWorkspaceRequest {
  name?: string;
  description?: string;
}

export interface AddWorkspaceMemberRequest {
  user_id: string;
  role_id: string;
}

export interface UpdateMemberRoleRequest {
  role_id: string;
}

export interface CreateFolderRequest {
  name: string;
  parent_id?: string | null;
}

export interface UpdateFolderRequest {
  name?: string;
  parent_id?: string | null;
}

export interface CreateBoardRequest {
  title: string;
  description?: string;
  folder_id?: string | null;
  width?: number;
  height?: number;
  background?: string;
  data?: string;
}

export interface UpdateBoardRequest {
  title?: string;
  description?: string;
  folder_id?: string | null;
  width?: number;
  height?: number;
  background?: string;
  is_public?: boolean;
  data?: string;
}

export interface GrantBoardPermissionRequest {
  user_id: string;
  role_id: string;
}

export interface CreateInvitationRequest {
  email: string;
  role_id: string;
}

export interface AcceptInvitationRequest {
  token: string;
  username: string;
  password: string;
}

// ─── WebSocket ───

export interface CursorPosition {
  x: number;
  y: number;
}

export interface WSCursorMessage {
  type: 'cursor';
  user_id: string;
  user_name: string;
  position: CursorPosition;
  color: string;
}

export interface WSBoardUpdateMessage {
  type: 'update';
  user_id: string;
  element_id: string;
  action: 'create' | 'update' | 'delete';
  data: string;
}

export interface WSUserJoinMessage {
  type: 'join';
  user_id: string;
  user_name: string;
  color: string;
}

export interface WSUserLeaveMessage {
  type: 'leave';
  user_id: string;
}

export type WSMessage =
  | WSCursorMessage
  | WSBoardUpdateMessage
  | WSUserJoinMessage
  | WSUserLeaveMessage;

// ─── Asset ───

export interface AssetUploadResponse {
  id: string;
  url: string;
}

// ─── Share ───

export interface ShareLink {
  id: string;
  board_id: string;
  token: string;
  permission: 'viewer' | 'editor';
  has_password: boolean;
  expires_at?: string;
  created_by: string;
  created_at: string;
  url: string;
}

export interface PublicBoard {
  board_id: string;
  title: string;
  data: string;
  permission: 'viewer' | 'editor';
  width: number;
  height: number;
  background: string;
}

export interface CreateShareLinkRequest {
  permission: 'viewer' | 'editor';
  password?: string;
  expires_at?: string;
}

// ─── Board Template ───

export interface BoardTemplateDTO {
  id: string;
  name: string;
  description?: string;
  category?: string;
  thumbnail?: string;
  data?: string;
  is_system: boolean;
  created_by?: string;
  created_at: string;
  updated_at: string;
}

export interface CreateTemplateRequest {
  name: string;
  description?: string;
  category?: string;
  thumbnail?: string;
  data?: string;
}

// ─── Comment ───

export interface Comment {
  id: string;
  board_id: string;
  shape_id: string;
  user_id: string;
  parent_id?: string;
  content: string;
  resolved: boolean;
  position_x?: number;
  position_y?: number;
  created_at: string;
  updated_at: string;
  user_name: string;
  user_avatar?: string;
  replies?: Comment[];
}

// ─── Chat Message ───

export interface ChatMessage {
  id: string;
  board_id: string;
  user_id: string;
  user_name: string;
  user_avatar?: string;
  content: string;
  created_at: string;
}

// ─── Notification ───

export interface Notification {
  id: string;
  type: string;
  title: string;
  body?: string;
  link?: string;
  read: boolean;
  created_at: string;
}

// ─── Admin ───

export interface AdminUserDTO {
  id: string;
  email: string;
  username: string;
  display_name: string | null;
  avatar_url: string | null;
  role: string;
  is_active: boolean;
  totp_enabled: boolean;
  last_login_at: string | null;
  created_at: string;
}

export interface AdminStatsDTO {
  total_users: number;
  active_users: number;
  total_workspaces: number;
  total_boards: number;
  total_comments: number;
}

export interface SMTPSettings {
  host: string;
  port: number;
  user: string;
  password: string;
  from: string;
  use_tls: boolean;
}

export interface UpdateSMTPSettingsRequest {
  host: string;
  port: number;
  user: string;
  password: string;
  from: string;
  use_tls: boolean;
}

// ─── Miro Import ───

export interface MiroBoardInfo {
  id: string;
  name: string;
  description?: string;
  created_at: string;
  modified_at: string;
}

export interface MiroImportDTO {
  id: string;
  board_id: string;
  source: 'file' | 'api';
  miro_board_id?: string;
  miro_board_name?: string;
  items_total: number;
  items_imported: number;
  status: 'pending' | 'processing' | 'completed' | 'failed';
  error?: string;
  created_at: string;
}
