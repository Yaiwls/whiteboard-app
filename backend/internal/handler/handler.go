package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/whiteboard-app/backend/internal/middleware"
	"github.com/whiteboard-app/backend/internal/models"
	"github.com/whiteboard-app/backend/internal/service"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterPublicRoutes registers routes that do NOT require authentication.
func (h *Handler) RegisterPublicRoutes(rg *gin.RouterGroup) {
	auth := rg.Group("/v1/auth")
	{
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)
		auth.POST("/login/ldap", h.LoginLDAP)
		auth.POST("/login/2fa", h.Verify2FA)
		auth.POST("/refresh", h.RefreshToken)
		auth.POST("/forgot-password", h.ForgotPassword)
		auth.POST("/reset-password", h.ResetPassword)
	}

	// Public share access
	rg.POST("/v1/share/:token/access", h.AccessShareLink)
	rg.GET("/v1/share/:token", h.GetShareLinkInfo)
}

// RegisterProtectedRoutes registers routes that REQUIRE authentication.
func (h *Handler) RegisterProtectedRoutes(rg *gin.RouterGroup) {
	// Auth routes that require authentication
	auth := rg.Group("/v1/auth")
	{
		auth.POST("/logout", h.Logout)
		auth.GET("/2fa/setup", h.Setup2FA)
		auth.POST("/2fa/enable", h.Enable2FA)
		auth.POST("/2fa/disable", h.Disable2FA)
	}

	users := rg.Group("/v1/users")
	{
		users.GET("/me", h.GetMe)
		users.PATCH("/me", h.UpdateMe)
		users.PUT("/me/password", h.ChangePassword)
	}

	workspaces := rg.Group("/v1/workspaces")
	{
		workspaces.POST("", h.CreateWorkspace)
		workspaces.GET("", h.ListWorkspaces)
		workspaces.GET("/:id", h.GetWorkspace)
		workspaces.PATCH("/:id", h.UpdateWorkspace)
		workspaces.DELETE("/:id", h.DeleteWorkspace)
		workspaces.POST("/:id/members", h.AddWorkspaceMember)
		workspaces.GET("/:id/members", h.ListMembers)
		workspaces.PATCH("/:id/members/:memberId", h.UpdateMemberRole)
		workspaces.DELETE("/:id/members/:memberId", h.RemoveWorkspaceMember)
		workspaces.POST("/:id/invite", h.InviteToWorkspace)
		workspaces.POST("/:id/invite/accept", h.AcceptInvitation)
		workspaces.POST("/:id/folders", h.CreateFolder)
		workspaces.GET("/:id/folders", h.ListFolders)
		workspaces.POST("/:id/boards", h.CreateBoard)
		workspaces.GET("/:id/boards", h.ListBoards)
		workspaces.POST("/:id/import/miro-file", h.ImportMiroFile)
		workspaces.POST("/:id/import/miro-api", h.ImportMiroAPI)
	}

	folders := rg.Group("/v1/folders")
	{
		folders.PATCH("/:id", h.UpdateFolder)
		folders.DELETE("/:id", h.DeleteFolder)
	}

	boards := rg.Group("/v1/boards")
	{
		boards.GET("/:id", h.GetBoard)
		boards.PATCH("/:id", h.UpdateBoard)
		boards.DELETE("/:id", h.DeleteBoard)
		boards.POST("/:id/duplicate", h.DuplicateBoard)
		boards.GET("/:id/permissions", h.GetBoardPermissions)
		boards.PATCH("/:id/permissions", h.SetBoardPermission)
		boards.GET("/:id/history", h.GetBoardHistory)
		boards.GET("/:id/history/:revision", h.GetBoardRevision)
		boards.POST("/:id/restore/:revision", h.RestoreRevision)
		boards.POST("/:id/save-as-template", h.SaveBoardAsTemplate)
		boards.POST("/:id/export", h.ExportBoard)
		boards.GET("/:id/comments", h.ListComments)
		boards.POST("/:id/comments", h.CreateComment)
		boards.PATCH("/:id/comments/:commentId", h.UpdateComment)
		boards.DELETE("/:id/comments/:commentId", h.DeleteComment)
		boards.GET("/:id/chat", h.ListChatMessages)
		boards.POST("/:id/chat", h.CreateChatMessage)

		// Share routes
		share := boards.Group("/:id/share")
		{
			share.POST("", h.CreateShareLink)
			share.GET("", h.ListShareLinks)
			share.DELETE("/:shareId", h.DeleteShareLink)
		}
	}

	assets := rg.Group("/v1/assets")
	{
		assets.POST("/upload", h.UploadAsset)
		assets.GET("/:id", h.GetAsset)
		assets.DELETE("/:id", h.DeleteAsset)
	}

	templates := rg.Group("/v1/templates")
	{
		templates.GET("", h.ListTemplates)
		templates.POST("", h.CreateTemplate)
		templates.DELETE("/:id", h.DeleteTemplate)
	}

	notifications := rg.Group("/v1/notifications")
	{
		notifications.GET("", h.ListNotifications)
		notifications.GET("/unread-count", h.GetUnreadNotificationCount)
		notifications.PATCH("/:id/read", h.MarkNotificationRead)
		notifications.PATCH("/read-all", h.MarkAllNotificationsRead)
	}

	// Miro API proxy routes
	miro := rg.Group("/v1/miro")
	{
		miro.POST("/boards", h.ListMiroBoards)
		miro.GET("/import/:id", h.GetMiroImportStatus)
	}

	// Admin routes
	admin := rg.Group("/v1/admin")
	admin.Use(middleware.AdminMiddleware())
	{
		admin.GET("/users", h.AdminListUsers)
		admin.GET("/users/:id", h.AdminGetUser)
		admin.PATCH("/users/:id", h.AdminUpdateUser)
		admin.DELETE("/users/:id", h.AdminDeleteUser)
		admin.POST("/users/:id/reset-password", h.AdminResetPassword)
		admin.PATCH("/users/:id/toggle-active", h.AdminToggleUserActive)
		admin.GET("/settings/smtp", h.AdminGetSMTPSettings)
		admin.PUT("/settings/smtp", h.AdminUpdateSMTPSettings)
		admin.POST("/settings/smtp/test", h.AdminTestEmail)
		admin.GET("/stats", h.AdminGetStats)
	}
}

// Helper to get user ID from context
func getUserID(c *gin.Context) string {
	return c.GetString("userID")
}

// --- Auth handlers ---

func (h *Handler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Email == "" || req.Password == "" || req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email, password and name are required"})
		return
	}

	resp, err := h.svc.Register(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.svc.Login(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) LoginLDAP(c *gin.Context) {
	var req models.LDAPLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.svc.LoginLDAP(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Verify2FA(c *gin.Context) {
	var req models.Login2FARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.svc.Verify2FA(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) RefreshToken(c *gin.Context) {
	var req models.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.svc.RefreshToken(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Logout(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refreshToken"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.svc.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req struct {
		Email string `json:"email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.svc.ForgotPassword(c.Request.Context(), req.Email); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "if the email exists, a reset link has been sent"})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req struct {
		Token       string `json:"token"`
		NewPassword string `json:"newPassword"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.svc.ResetPassword(c.Request.Context(), req.Token, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password reset successfully"})
}

func (h *Handler) Setup2FA(c *gin.Context) {
	userID := getUserID(c)
	secret, qrURI, err := h.svc.Setup2FA(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"secret": secret, "qrUri": qrURI})
}

func (h *Handler) Enable2FA(c *gin.Context) {
	var req struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	codes, err := h.svc.Enable2FA(c.Request.Context(), userID, req.Code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"recoveryCodes": codes})
}

func (h *Handler) Disable2FA(c *gin.Context) {
	var req struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	if err := h.svc.Disable2FA(c.Request.Context(), userID, req.Code); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "2FA disabled"})
}

// --- User handlers ---

func (h *Handler) GetMe(c *gin.Context) {
	userID := getUserID(c)
	user, err := h.svc.GetMe(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *Handler) UpdateMe(c *gin.Context) {
	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	user, err := h.svc.UpdateMe(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *Handler) ChangePassword(c *gin.Context) {
	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	if err := h.svc.ChangePassword(c.Request.Context(), userID, req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "password changed"})
}

// --- Workspace handlers ---

func (h *Handler) CreateWorkspace(c *gin.Context) {
	var req models.CreateWorkspaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	ws, err := h.svc.CreateWorkspace(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, ws)
}

func (h *Handler) GetWorkspace(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	ws, err := h.svc.GetWorkspace(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ws)
}

func (h *Handler) ListWorkspaces(c *gin.Context) {
	userID := getUserID(c)
	workspaces, err := h.svc.ListWorkspaces(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, workspaces)
}

func (h *Handler) UpdateWorkspace(c *gin.Context) {
	var req models.UpdateWorkspaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	id := c.Param("id")

	ws, err := h.svc.UpdateWorkspace(c.Request.Context(), userID, id, req)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ws)
}

func (h *Handler) DeleteWorkspace(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	if err := h.svc.DeleteWorkspace(c.Request.Context(), userID, id); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "workspace deleted"})
}

func (h *Handler) AddWorkspaceMember(c *gin.Context) {
	var req models.AddWorkspaceMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	wsID := c.Param("id")

	if err := h.svc.AddWorkspaceMember(c.Request.Context(), userID, wsID, req); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "member added"})
}

func (h *Handler) ListMembers(c *gin.Context) {
	userID := getUserID(c)
	wsID := c.Param("id")

	members, err := h.svc.ListMembers(c.Request.Context(), userID, wsID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, members)
}

func (h *Handler) UpdateMemberRole(c *gin.Context) {
	var req struct {
		RoleID int `json:"roleId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	wsID := c.Param("id")
	memberID := c.Param("memberId")

	if err := h.svc.UpdateMemberRole(c.Request.Context(), userID, wsID, memberID, req.RoleID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "role updated"})
}

func (h *Handler) RemoveWorkspaceMember(c *gin.Context) {
	userID := getUserID(c)
	wsID := c.Param("id")
	memberID := c.Param("memberId")

	if err := h.svc.RemoveWorkspaceMember(c.Request.Context(), userID, wsID, memberID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "member removed"})
}

func (h *Handler) InviteToWorkspace(c *gin.Context) {
	var req models.CreateInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	wsID := c.Param("id")

	inv, err := h.svc.InviteToWorkspace(c.Request.Context(), userID, wsID, req)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, inv)
}

func (h *Handler) AcceptInvitation(c *gin.Context) {
	var req struct {
		Token string `json:"token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.svc.AcceptInvitation(c.Request.Context(), req.Token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// --- Folder handlers ---

func (h *Handler) CreateFolder(c *gin.Context) {
	var req models.CreateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	wsID := c.Param("id")
	req.WorkspaceID = wsID

	folder, err := h.svc.CreateFolder(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, folder)
}

func (h *Handler) ListFolders(c *gin.Context) {
	userID := getUserID(c)
	wsID := c.Param("id")

	folders, err := h.svc.ListFolders(c.Request.Context(), userID, wsID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, folders)
}

func (h *Handler) UpdateFolder(c *gin.Context) {
	var req models.UpdateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	id := c.Param("id")

	folder, err := h.svc.UpdateFolder(c.Request.Context(), userID, id, req)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, folder)
}

func (h *Handler) DeleteFolder(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	if err := h.svc.DeleteFolder(c.Request.Context(), userID, id); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "folder deleted"})
}

// --- Board handlers ---

func (h *Handler) CreateBoard(c *gin.Context) {
	var req models.CreateBoardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	wsID := c.Param("id")
	req.WorkspaceID = wsID

	board, err := h.svc.CreateBoard(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, board)
}

func (h *Handler) ListBoards(c *gin.Context) {
	userID := getUserID(c)
	wsID := c.Param("id")

	var folderID *string
	if fid := c.Query("folderId"); fid != "" {
		folderID = &fid
	}

	boards, err := h.svc.ListBoards(c.Request.Context(), userID, wsID, folderID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, boards)
}

func (h *Handler) GetBoard(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	board, err := h.svc.GetBoard(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, board)
}

func (h *Handler) UpdateBoard(c *gin.Context) {
	var req models.UpdateBoardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	id := c.Param("id")

	board, err := h.svc.UpdateBoard(c.Request.Context(), userID, id, req)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, board)
}

func (h *Handler) DeleteBoard(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	if err := h.svc.DeleteBoard(c.Request.Context(), userID, id); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "board deleted"})
}

func (h *Handler) DuplicateBoard(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	board, err := h.svc.DuplicateBoard(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, board)
}

func (h *Handler) GetBoardPermissions(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")

	perms, err := h.svc.GetBoardPermissions(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, perms)
}

func (h *Handler) SetBoardPermission(c *gin.Context) {
	var req models.GrantBoardPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	id := c.Param("id")

	if err := h.svc.SetBoardPermission(c.Request.Context(), userID, id, req); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "permission updated"})
}

// --- History handlers ---

func (h *Handler) GetBoardHistory(c *gin.Context) {
	id := c.Param("id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	history, err := h.svc.GetBoardHistory(c.Request.Context(), id, limit, offset)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, history)
}

func (h *Handler) GetBoardRevision(c *gin.Context) {
	id := c.Param("id")
	revision, err := strconv.ParseInt(c.Param("revision"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid revision"})
		return
	}

	h, err := h.svc.GetBoardRevision(c.Request.Context(), id, revision)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, h)
}

func (h *Handler) RestoreRevision(c *gin.Context) {
	userID := getUserID(c)
	id := c.Param("id")
	revision, err := strconv.ParseInt(c.Param("revision"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid revision"})
		return
	}

	if err := h.svc.RestoreRevision(c.Request.Context(), id, userID, revision); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "revision restored"})
}

// --- Asset handlers ---

func (h *Handler) UploadAsset(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}
	defer file.Close()

	contentType := header.Header.Get("Content-Type")
	assetID, err := h.svc.UploadAsset(c.Request.Context(), file, header.Filename, contentType, header.Size)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": assetID})
}

func (h *Handler) GetAsset(c *gin.Context) {
	// Redirect to MinIO or serve directly
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{"id": id, "url": fmt.Sprintf("/assets/%s", id)})
}

func (h *Handler) DeleteAsset(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.DeleteAsset(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "asset deleted"})
}

// --- Share Link handlers ---

func (h *Handler) CreateShareLink(c *gin.Context) {
	var req models.CreateShareLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	boardID := c.Param("id")

	link, err := h.svc.CreateShareLink(c.Request.Context(), userID, boardID, req)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, link)
}

func (h *Handler) ListShareLinks(c *gin.Context) {
	userID := getUserID(c)
	boardID := c.Param("id")

	links, err := h.svc.ListShareLinks(c.Request.Context(), userID, boardID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, links)
}

func (h *Handler) DeleteShareLink(c *gin.Context) {
	userID := getUserID(c)
	shareID := c.Param("shareId")

	if err := h.svc.DeleteShareLink(c.Request.Context(), userID, shareID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "share link deleted"})
}

func (h *Handler) AccessShareLink(c *gin.Context) {
	token := c.Param("token")
	var req models.AccessShareLinkRequest
	// Password may be empty for links without password protection
	_ = c.ShouldBindJSON(&req)

	board, err := h.svc.AccessShareLink(c.Request.Context(), token, req.Password)
	if err != nil {
		status := http.StatusNotFound
		if err.Error() == "invalid password" {
			status = http.StatusUnauthorized
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, board)
}

func (h *Handler) GetShareLinkInfo(c *gin.Context) {
	token := c.Param("token")

	link, err := h.svc.GetShareLinkBoardInfo(c.Request.Context(), token)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, link)
}

// --- Template handlers ---

func (h *Handler) ListTemplates(c *gin.Context) {
	var category *string
	if cat := c.Query("category"); cat != "" {
		category = &cat
	}

	templates, err := h.svc.ListTemplates(c.Request.Context(), category)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, templates)
}

func (h *Handler) CreateTemplate(c *gin.Context) {
	var req models.CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	template, err := h.svc.CreateTemplate(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, template)
}

func (h *Handler) SaveBoardAsTemplate(c *gin.Context) {
	var req models.CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	boardID := c.Param("id")

	template, err := h.svc.SaveBoardAsTemplate(c.Request.Context(), userID, boardID, req)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, template)
}

func (h *Handler) DeleteTemplate(c *gin.Context) {
	userID := getUserID(c)
	templateID := c.Param("id")

	if err := h.svc.DeleteTemplate(c.Request.Context(), userID, templateID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "template deleted"})
}

// --- Export handler ---

func (h *Handler) ExportBoard(c *gin.Context) {
	userID := getUserID(c)
	boardID := c.Param("id")

	board, err := h.svc.GetBoard(c.Request.Context(), userID, boardID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	format := c.DefaultQuery("format", "json")
	switch format {
	case "json":
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s.json", boardID))
		c.Data(http.StatusOK, "application/json", []byte(board.Data))
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported format, use 'json'"})
	}
}

// --- Comment handlers ---

func (h *Handler) CreateComment(c *gin.Context) {
	var req models.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := getUserID(c)
	boardID := c.Param("id")
	comment, err := h.svc.CreateComment(c.Request.Context(), userID, boardID, req)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, comment)
}

func (h *Handler) ListComments(c *gin.Context) {
	userID := getUserID(c)
	boardID := c.Param("id")
	comments, err := h.svc.ListComments(c.Request.Context(), userID, boardID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, comments)
}

func (h *Handler) UpdateComment(c *gin.Context) {
	var req models.UpdateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := getUserID(c)
	commentID := c.Param("commentId")
	comment, err := h.svc.UpdateComment(c.Request.Context(), userID, commentID, req)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, comment)
}

func (h *Handler) DeleteComment(c *gin.Context) {
	userID := getUserID(c)
	commentID := c.Param("commentId")
	if err := h.svc.DeleteComment(c.Request.Context(), userID, commentID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "comment deleted"})
}

// --- Chat handlers ---

func (h *Handler) CreateChatMessage(c *gin.Context) {
	var req models.CreateChatMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := getUserID(c)
	boardID := c.Param("id")
	msg, err := h.svc.CreateChatMessage(c.Request.Context(), userID, boardID, req)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, msg)
}

func (h *Handler) ListChatMessages(c *gin.Context) {
	userID := getUserID(c)
	boardID := c.Param("id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	messages, err := h.svc.ListChatMessages(c.Request.Context(), userID, boardID, limit, offset)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, messages)
}

// --- Notification handlers ---

func (h *Handler) ListNotifications(c *gin.Context) {
	userID := getUserID(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	notifications, err := h.svc.ListNotifications(c.Request.Context(), userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, notifications)
}

func (h *Handler) GetUnreadNotificationCount(c *gin.Context) {
	userID := getUserID(c)
	count, err := h.svc.GetUnreadNotificationCount(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (h *Handler) MarkNotificationRead(c *gin.Context) {
	userID := getUserID(c)
	notificationID := c.Param("id")
	if err := h.svc.MarkNotificationRead(c.Request.Context(), userID, notificationID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "notification marked as read"})
}

func (h *Handler) MarkAllNotificationsRead(c *gin.Context) {
	userID := getUserID(c)
	if err := h.svc.MarkAllNotificationsRead(c.Request.Context(), userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "all notifications marked as read"})
}

// --- Miro Import handlers ---

func (h *Handler) ImportMiroFile(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}
	defer file.Close()

	fileData, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read file"})
		return
	}

	userID := getUserID(c)
	workspaceID := c.Param("id")

	result, err := h.svc.ImportMiroFile(c.Request.Context(), userID, workspaceID, json.RawMessage(fileData))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *Handler) ImportMiroAPI(c *gin.Context) {
	var req models.ImportMiroAPIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := getUserID(c)
	workspaceID := c.Param("id")

	result, err := h.svc.ImportMiroAPI(c.Request.Context(), userID, workspaceID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *Handler) ListMiroBoards(c *gin.Context) {
	var req struct {
		AccessToken string `json:"access_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	boards, err := h.svc.ListMiroBoards(c.Request.Context(), req.AccessToken)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, boards)
}

func (h *Handler) GetMiroImportStatus(c *gin.Context) {
	userID := getUserID(c)
	importID := c.Param("id")

	result, err := h.svc.GetMiroImportStatus(c.Request.Context(), userID, importID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// --- Admin handlers ---

func (h *Handler) AdminListUsers(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	users, total, err := h.svc.AdminListUsers(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": users, "total": total})
}

func (h *Handler) AdminGetUser(c *gin.Context) {
	userID := c.Param("id")
	user, err := h.svc.AdminGetUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *Handler) AdminUpdateUser(c *gin.Context) {
	var req models.AdminUpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.Param("id")
	user, err := h.svc.AdminUpdateUser(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *Handler) AdminDeleteUser(c *gin.Context) {
	userID := c.Param("id")
	if err := h.svc.AdminDeleteUser(c.Request.Context(), userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "user deleted"})
}

func (h *Handler) AdminResetPassword(c *gin.Context) {
	var req models.AdminResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.Param("id")
	if err := h.svc.AdminResetPassword(c.Request.Context(), userID, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "password reset successfully"})
}

func (h *Handler) AdminToggleUserActive(c *gin.Context) {
	userID := c.Param("id")
	newActive, err := h.svc.AdminToggleUserActive(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"is_active": newActive})
}

func (h *Handler) AdminGetSMTPSettings(c *gin.Context) {
	settings, err := h.svc.GetSMTPSettings(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, settings)
}

func (h *Handler) AdminUpdateSMTPSettings(c *gin.Context) {
	var req models.UpdateSMTPSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.svc.UpdateSMTPSettings(c.Request.Context(), req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "SMTP settings updated"})
}

func (h *Handler) AdminTestEmail(c *gin.Context) {
	var req models.TestEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.svc.TestEmail(c.Request.Context(), req.To); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "test email sent"})
}

func (h *Handler) AdminGetStats(c *gin.Context) {
	stats, err := h.svc.GetAdminStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}
