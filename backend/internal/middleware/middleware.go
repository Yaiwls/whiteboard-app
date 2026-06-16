package middleware

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/whiteboard-app/backend/internal/auth"
	"github.com/whiteboard-app/backend/internal/config"
	"github.com/whiteboard-app/backend/internal/repository"
)

// ─── Auth Middleware ───

// AuthMiddleware validates the Bearer token from the Authorization header.
// On success, it sets "userID", "email", and "authType" in the gin context.
// On failure, it aborts with 401 Unauthorized.
func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "missing authorization header",
			})
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "invalid authorization header format",
			})
			c.Abort()
			return
		}

		claims, err := auth.ParseAccessToken(parts[1], cfg.JWTSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "invalid or expired token",
			})
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("authType", claims.AuthType)
		c.Set("userRole", claims.Role)
		c.Set("is2FAVerified", claims.Is2FAVerified)
		c.Next()
	}
}

// ─── Optional Auth Middleware ───

// OptionalAuthMiddleware works like AuthMiddleware but does not block the request
// if no token is present or it is invalid. It still sets context values when valid.
func OptionalAuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.Next()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.Next()
			return
		}

		claims, err := auth.ParseAccessToken(parts[1], cfg.JWTSecret)
		if err != nil {
			c.Next()
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("authType", claims.AuthType)
		c.Set("userRole", claims.Role)
		c.Set("is2FAVerified", claims.Is2FAVerified)
		c.Next()
	}
}

// ─── Require Role Middleware ───

// RequireRole checks that the authenticated user has the specified role within the workspace
// identified by the "workspaceId" URL parameter. It looks up the workspace membership
// and compares the role name. The required role hierarchy is: admin > editor > viewer.
func RequireRole(repo *repository.PostgresRepo, requiredRole string) gin.HandlerFunc {
	roleHierarchy := map[string]int{
		"admin":  3,
		"editor": 2,
		"viewer": 1,
	}

	return func(c *gin.Context) {
		userIDStr, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "authentication required",
			})
			c.Abort()
			return
		}

		workspaceIDStr := c.Param("workspaceId")
		if workspaceIDStr == "" {
			workspaceIDStr = c.Param("wsId")
		}
		if workspaceIDStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "workspace ID not found in URL",
			})
			c.Abort()
			return
		}

		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "invalid user ID",
			})
			c.Abort()
			return
		}

		workspaceID, err := uuid.Parse(workspaceIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "invalid workspace ID",
			})
			c.Abort()
			return
		}

		member, err := repo.WorkspaceMember.GetByWorkspaceAndUser(c.Request.Context(), workspaceID, userID)
		if err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   "access denied: not a member of this workspace",
			})
			c.Abort()
			return
		}

		if member.Role == nil {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   "access denied: member has no role assigned",
			})
			c.Abort()
			return
		}

		memberLevel, ok := roleHierarchy[member.Role.Name]
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   "access denied: unknown role",
			})
			c.Abort()
			return
		}

		requiredLevel, ok := roleHierarchy[requiredRole]
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "invalid required role configuration",
			})
			c.Abort()
			return
		}

		if memberLevel < requiredLevel {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   fmt.Sprintf("insufficient permissions: requires %s role or higher", requiredRole),
			})
			c.Abort()
			return
		}

		c.Set("workspaceMemberRole", member.Role.Name)
		c.Next()
	}
}

// ─── Board Access Middleware ───

// CanAccessBoard checks that the authenticated user has at least the minRole level
// of access to the board identified by the "boardId" URL parameter.
// It first checks board_permissions for an explicit per-board override, then
// falls back to the workspace membership role.
func CanAccessBoard(repo *repository.PostgresRepo, minRole string) gin.HandlerFunc {
	roleHierarchy := map[string]int{
		"admin":  3,
		"editor": 2,
		"viewer": 1,
	}

	return func(c *gin.Context) {
		userIDStr, exists := c.Get("userID")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "authentication required",
			})
			c.Abort()
			return
		}

		boardIDStr := c.Param("boardId")
		if boardIDStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "board ID not found in URL",
			})
			c.Abort()
			return
		}

		userID, err := uuid.Parse(userIDStr.(string))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "invalid user ID",
			})
			c.Abort()
			return
		}

		boardID, err := uuid.Parse(boardIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "invalid board ID",
			})
			c.Abort()
			return
		}

		// First, check board_permissions for an explicit per-board permission.
		var effectiveRole string
		boardPerm, err := repo.BoardPermission.GetByBoardAndUser(c.Request.Context(), boardID, userID)
		if err == nil && boardPerm.Role != nil {
			effectiveRole = boardPerm.Role.Name
		}

		// If no board-level permission, fall back to workspace membership.
		if effectiveRole == "" {
			// Get the board to find its workspace.
			board, err := repo.Board.GetByID(c.Request.Context(), boardID)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{
					"success": false,
					"error":   "board not found",
				})
				c.Abort()
				return
			}

			member, err := repo.WorkspaceMember.GetByWorkspaceAndUser(c.Request.Context(), board.WorkspaceID, userID)
			if err != nil {
				// Check if board is public — if so, grant viewer access.
				if board.IsPublic && minRole == "viewer" {
					c.Set("boardAccessRole", "viewer")
					c.Next()
					return
				}
				c.JSON(http.StatusForbidden, gin.H{
					"success": false,
					"error":   "access denied: not a member of this board's workspace",
				})
				c.Abort()
				return
			}

			if member.Role != nil {
				effectiveRole = member.Role.Name
			}
		}

		if effectiveRole == "" {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   "access denied: no role assigned",
			})
			c.Abort()
			return
		}

		userLevel, ok := roleHierarchy[effectiveRole]
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   "access denied: unknown role",
			})
			c.Abort()
			return
		}

		requiredLevel, ok := roleHierarchy[minRole]
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "invalid required role configuration",
			})
			c.Abort()
			return
		}

		if userLevel < requiredLevel {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   fmt.Sprintf("insufficient permissions: requires %s role or higher", minRole),
			})
			c.Abort()
			return
		}

		c.Set("boardAccessRole", effectiveRole)
		c.Next()
	}
}

// ─── CORS Middleware ───

// CORSMiddleware returns a gin.HandlerFunc that sets CORS headers using gin-contrib/cors.
// In development mode (when devMode is true), AllowAllOrigins is set to true.
func CORSMiddleware(devMode bool) gin.HandlerFunc {
	corsConfig := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}

	if devMode {
		corsConfig.AllowAllOrigins = true
	} else {
		corsConfig.AllowOrigins = []string{} // Must be configured via config in production
	}

	return cors.New(corsConfig)
}

// ─── Logging Middleware ───

// LoggingMiddleware logs each request's method, path, status code, and latency.
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		log.Printf("[%s] %s %d %s", method, path, status, latency)
	}
}

// ─── Admin Middleware ───

// AdminMiddleware checks that the authenticated user has the "admin" global role.
// Must be used AFTER AuthMiddleware.
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("userRole")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			c.Abort()
			return
		}

		if role.(string) != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "admin access required"})
			c.Abort()
			return
		}

		c.Next()
	}
}
