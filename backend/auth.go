package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"net/mail"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"portfolio/models"
	"portfolio/utils"
)

const (
	tokenIssuer   = "portfolio-api"
	tokenAudience = "portfolio-admin"
	tokenLifetime = 15 * time.Minute
)

var (
	ErrAuthUnavailable    = errors.New("admin authentication is not configured")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid or expired access token")
)

type AuthService struct {
	email        string
	passwordHash []byte
	signingKey   []byte

	mu      sync.Mutex
	revoked map[string]time.Time
}

func AuthFromEnv() (*AuthService, error) {
	return NewAuthService(
		os.Getenv("ADMIN_EMAIL"),
		os.Getenv("ADMIN_PASSWORD_HASH"),
		os.Getenv("JWT_SECRET"),
	)
}

func NewAuthService(email, passwordHash, secret string) (*AuthService, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return nil, ErrAuthUnavailable
	}

	cost, err := bcrypt.Cost([]byte(passwordHash))
	if err != nil || cost < 10 || cost > 14 {
		return nil, ErrAuthUnavailable
	}

	key, err := base64.StdEncoding.DecodeString(secret)
	if err != nil || len(key) < 32 {
		return nil, ErrAuthUnavailable
	}

	return &AuthService{
		email:        email,
		passwordHash: []byte(passwordHash),
		signingKey:   key,
		revoked:      make(map[string]time.Time),
	}, nil
}

func (s *AuthService) Login(request models.LoginRequest) (models.TokenResponse, error) {
	if s == nil {
		return models.TokenResponse{}, ErrAuthUnavailable
	}

	email := strings.ToLower(strings.TrimSpace(request.Email))
	if request.Password == "" || len(request.Password) > 72 {
		return models.TokenResponse{}, ErrInvalidCredentials
	}

	// Verify the password even when the email is wrong.
	err := bcrypt.CompareHashAndPassword(s.passwordHash, []byte(request.Password))
	if err != nil || email != s.email {
		return models.TokenResponse{}, ErrInvalidCredentials
	}

	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return models.TokenResponse{}, err
	}

	now := time.Now()
	claims := models.Claims{
		Role: "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    tokenIssuer,
			Subject:   s.email,
			Audience:  jwt.ClaimStrings{tokenAudience},
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenLifetime)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        base64.RawURLEncoding.EncodeToString(id),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.signingKey)
	if err != nil {
		return models.TokenResponse{}, err
	}

	return models.TokenResponse{
		AccessToken: signed,
		TokenType:   "Bearer",
		ExpiresIn:   int64(tokenLifetime.Seconds()),
	}, nil
}

func (s *AuthService) Verify(rawToken string) (*models.Claims, error) {
	if s == nil {
		return nil, ErrAuthUnavailable
	}
	if rawToken == "" || len(rawToken) > 4096 {
		return nil, ErrInvalidToken
	}

	claims := &models.Claims{}
	token, err := jwt.ParseWithClaims(rawToken, claims, s.tokenKey,
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(tokenIssuer),
		jwt.WithAudience(tokenAudience),
		jwt.WithExpirationRequired(),
		jwt.WithNotBeforeRequired(),
		jwt.WithIssuedAt(),
	)

	if err != nil || !token.Valid || claims.Subject != s.email || claims.ID == "" || claims.IssuedAt == nil || claims.Role == "" {
		return nil, ErrInvalidToken
	}

	s.mu.Lock()
	expiry, revoked := s.revoked[claims.ID]
	s.mu.Unlock()
	if revoked && time.Now().Before(expiry) {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// Logout revokes the current access token until it expires in this process.
func (s *AuthService) Logout(claims *models.Claims) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for id, expires := range s.revoked {
		if !now.Before(expires) {
			delete(s.revoked, id)
		}
	}
	s.revoked[claims.ID] = claims.ExpiresAt.Time
}

func (s *AuthService) tokenKey(_ *jwt.Token) (any, error) {
	return s.signingKey, nil
}

type contextKey int

const claimsKey contextKey = iota

type authMiddleware struct {
	service *AuthService
	next    http.HandlerFunc
}

func (s *AuthService) Authenticate(next http.HandlerFunc) http.HandlerFunc {
	m := &authMiddleware{service: s, next: next}
	return m.authenticate
}

func (m *authMiddleware) authenticate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	header := strings.Fields(r.Header.Get("Authorization"))
	if len(header) != 2 || !strings.EqualFold(header[0], "Bearer") {
		unauthorized(w)
		return
	}

	claims, err := m.service.Verify(header[1])
	if err != nil {
		unauthorized(w)
		return
	}

	ctx := context.WithValue(r.Context(), claimsKey, claims)
	m.next.ServeHTTP(w, r.WithContext(ctx))
}

func (s *AuthService) Authorize(next http.HandlerFunc) http.HandlerFunc {
	m := &authMiddleware{service: s, next: next}
	return m.authorize
}

func (m *authMiddleware) authorize(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	if claims == nil {
		unauthorized(w)
		return
	}
	if claims.Role != "admin" {
		utils.Error(w, http.StatusForbidden, "Insufficient permissions")
		return
	}
	m.next.ServeHTTP(w, r)
}

func getClaims(r *http.Request) *models.Claims {
	claims, _ := r.Context().Value(claimsKey).(*models.Claims)
	return claims
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	utils.Error(w, http.StatusUnauthorized, "Valid access token required")
}

func (s *AuthService) LoginHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	var request models.LoginRequest
	if err := utils.DecodeJSON(w, r, &request, 4096); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid JSON request")
		return
	}

	response, err := s.Login(request)
	switch {
	case errors.Is(err, ErrAuthUnavailable):
		utils.Error(w, http.StatusServiceUnavailable, "Admin login is not configured")
	case errors.Is(err, ErrInvalidCredentials):
		utils.Error(w, http.StatusUnauthorized, "Invalid email or password")
	case err != nil:
		utils.Error(w, http.StatusInternalServerError, "Unable to create access token")
	default:
		utils.JSON(w, http.StatusOK, response)
	}
}

func (s *AuthService) Me(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	if claims == nil {
		unauthorized(w)
		return
	}
	utils.JSON(w, http.StatusOK, models.AuthUser{
		Email: claims.Subject,
		Role:  claims.Role,
	})
}

func (s *AuthService) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	if claims == nil {
		unauthorized(w)
		return
	}
	s.Logout(claims)
	w.WriteHeader(http.StatusNoContent)
}
