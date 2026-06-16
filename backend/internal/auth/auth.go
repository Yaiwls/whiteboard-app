package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"

	"github.com/whiteboard-app/backend/internal/config"
)

// ─── JWT Claims ───

// TokenClaims holds the claims for an access token.
type TokenClaims struct {
	UserID       string `json:"user_id"`
	Email        string `json:"email"`
	AuthType     string `json:"auth_type"`       // "local" or "ldap"
	Role         string `json:"role"`             // "admin", "editor", "viewer"
	Is2FAVerified bool  `json:"is_2fa_verified"`  // true after 2FA validation
	jwt.RegisteredClaims
}

// RefreshClaims holds the claims for a refresh token.
type RefreshClaims struct {
	UserID    string `json:"user_id"`
	SessionID string `json:"session_id"`
	jwt.RegisteredClaims
}

// LDAPUser holds information returned from a successful LDAP authentication.
type LDAPUser struct {
	DN     string
	Email  string
	Name   string
	Groups []string
}

// ─── Access Token ───

// GenerateAccessToken creates a new HS256 JWT access token for the given user.
func GenerateAccessToken(userID, email, authType, role string, is2FAVerified bool, secret string, ttl time.Duration) (string, error) {
	now := time.Now()
	expiresAt := now.Add(ttl)

	claims := TokenClaims{
		UserID:        userID,
		Email:         email,
		AuthType:      authType,
		Role:          role,
		Is2FAVerified: is2FAVerified,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "whiteboard-app",
			Subject:   userID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return tokenStr, nil
}

// ─── Refresh Token ───

// GenerateRefreshToken creates a new HS256 JWT refresh token for the given user and session.
func GenerateRefreshToken(userID, sessionID, secret string, ttl time.Duration) (string, error) {
	now := time.Now()
	expiresAt := now.Add(ttl)

	claims := RefreshClaims{
		UserID:    userID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "whiteboard-app",
			Subject:   userID,
			ID:        generateJTI(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("sign refresh token: %w", err)
	}
	return tokenStr, nil
}

// ─── Token Parsing ───

// ParseAccessToken validates and parses an access token string, returning its claims.
func ParseAccessToken(tokenString, secret string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse access token: %w", err)
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid access token claims")
	}
	return claims, nil
}

// ParseRefreshToken validates and parses a refresh token string, returning its claims.
func ParseRefreshToken(tokenString, secret string) (*RefreshClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &RefreshClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse refresh token: %w", err)
	}

	claims, ok := token.Claims.(*RefreshClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid refresh token claims")
	}
	return claims, nil
}

// ─── Password Hashing ───

// HashPassword hashes a password using bcrypt with cost 12.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// CheckPassword compares a plaintext password against a bcrypt hash.
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// ─── LDAP Authentication ───

// LDAPAuthenticate connects to the LDAP server, binds with the service account,
// searches for the user by sAMAccountName, and verifies their password.
// Returns an LDAPUser with DN, Email, Name, and Groups on success.
func LDAPAuthenticate(cfg *config.Config, username, password string) (*LDAPUser, error) {
	if cfg.LDAPHost == "" {
		return nil, fmt.Errorf("LDAP is not configured")
	}

	// Build the LDAP connection URL.
	scheme := "ldap"
	if cfg.LDAPUseSSL {
		scheme = "ldaps"
	}
	ldapURL := fmt.Sprintf("%s://%s:%d", scheme, cfg.LDAPHost, cfg.LDAPPort)

	// Connect to the LDAP server.
	l, err := ldap.DialURL(ldapURL)
	if err != nil {
		return nil, fmt.Errorf("connect to LDAP server: %w", err)
	}
	defer l.Close()

	// Bind with the service account for searching.
	if cfg.LDAPBindDN != "" {
		if err := l.Bind(cfg.LDAPBindDN, cfg.LDAPBindPassword); err != nil {
			return nil, fmt.Errorf("LDAP service bind: %w", err)
		}
	}

	// Search for the user by sAMAccountName.
	filter := fmt.Sprintf("(sAMAccountName=%s)", ldap.EscapeFilter(username))
	searchReq := ldap.NewSearchRequest(
		cfg.LDAPBaseDN,
		ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 1, 0, false,
		filter,
		[]string{"dn", "mail", "cn", "displayName", "memberOf"},
		nil,
	)

	sr, err := l.Search(searchReq)
	if err != nil {
		return nil, fmt.Errorf("LDAP search: %w", err)
	}

	if len(sr.Entries) == 0 {
		return nil, fmt.Errorf("LDAP user not found: %s", username)
	}

	entry := sr.Entries[0]
	userDN := entry.DN
	userEmail := entry.GetAttributeValue("mail")
	if userEmail == "" {
		userEmail = fmt.Sprintf("%s@ldap.local", username)
	}
	userName := entry.GetAttributeValue("displayName")
	if userName == "" {
		userName = entry.GetAttributeValue("cn")
	}
	if userName == "" {
		userName = username
	}

	// Extract group names from memberOf attribute.
	var groups []string
	for _, val := range entry.GetAttributeValues("memberOf") {
		// Extract CN from DN, e.g. "CN=Admins,OU=Groups,DC=example,DC=com" -> "Admins"
		parts := strings.SplitN(val, ",", 2)
		cnPart := parts[0]
		if strings.HasPrefix(cnPart, "CN=") {
			groups = append(groups, strings.TrimPrefix(cnPart, "CN="))
		} else {
			groups = append(groups, cnPart)
		}
	}

	// Verify the user's password by binding as them.
	if err := l.Bind(userDN, password); err != nil {
		return nil, fmt.Errorf("LDAP user bind (invalid credentials): %w", err)
	}

	return &LDAPUser{
		DN:     userDN,
		Email:  userEmail,
		Name:   userName,
		Groups: groups,
	}, nil
}

// ─── TOTP (2FA) ───

// GenerateTOTPSecret creates a new TOTP secret for the given account email.
func GenerateTOTPSecret(email string) (string, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "Whiteboard App",
		AccountName: email,
		Period:      30,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return "", fmt.Errorf("generate TOTP secret: %w", err)
	}
	return key.Secret(), nil
}

// GenerateTOTPURI returns an otpauth://totp/ URI for the given email and TOTP secret,
// suitable for rendering in a QR code.
func GenerateTOTPURI(email, secret string) string {
	return fmt.Sprintf("otpauth://totp/Whiteboard+App:%s?secret=%s&issuer=Whiteboard+App", email, secret)
}

// ValidateTOTPCode checks whether the given TOTP code is valid for the secret.
func ValidateTOTPCode(secret, code string) bool {
	return totp.Validate(code, secret)
}

// ─── Recovery Codes ───

// GenerateRecoveryCodes generates 10 random 8-character hex recovery codes.
func GenerateRecoveryCodes() ([]string, error) {
	codes := make([]string, 10)
	for i := range codes {
		b := make([]byte, 4) // 4 bytes = 8 hex characters
		if _, err := rand.Read(b); err != nil {
			return nil, fmt.Errorf("generate recovery code: %w", err)
		}
		codes[i] = hex.EncodeToString(b)
	}
	return codes, nil
}

// ─── Helpers ───

func generateJTI() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ValidateToken is a convenience wrapper that validates an access token using
// the config's JWT secret. This is kept for backward compatibility with the
// middleware and websocket packages.
func ValidateToken(cfg *config.Config, tokenStr string) (*TokenClaims, error) {
	return ParseAccessToken(tokenStr, cfg.JWTSecret)
}
