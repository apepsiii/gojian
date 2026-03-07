package auth

import (
	"context"
	"errors"
	"time"

	"cbt_apep/internal/audit"
	"cbt_apep/internal/config"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrInactiveUser = errors.New("user is inactive")
var ErrUnsupportedAuthMode = errors.New("unsupported auth mode")
var ErrInvalidToken = errors.New("invalid token")

type Service struct {
	config     *config.Config
	repository UserRepository
	audit      *audit.Service
	now        func() time.Time
}

func NewService(cfg *config.Config, repository UserRepository, auditService *audit.Service) *Service {
	return &Service{
		config:     cfg,
		repository: repository,
		audit:      auditService,
		now:        time.Now,
	}
}

func (s *Service) Login(ctx context.Context, username, password string) (string, *User, error) {
	if s.config.Auth.Mode != "jwt" {
		return "", nil, ErrUnsupportedAuthMode
	}

	user, err := s.repository.FindByUsername(ctx, username)
	if err != nil {
		return "", nil, ErrInvalidCredentials
	}
	if !user.IsActive {
		return "", nil, ErrInactiveUser
	}
	if err := CheckPassword(user.PasswordHash, password); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	token, err := s.issueAccessToken(user)
	if err != nil {
		return "", nil, err
	}

	if s.audit != nil {
		actorID := user.ID
		_ = s.audit.Log(ctx, audit.Entry{
			ActorType: "user",
			ActorID:   &actorID,
			EventName: "auth.login.success",
			EntityType: "users",
			EntityID:  &actorID,
		}, map[string]interface{}{"username": user.Username, "role": user.Role})
	}

	return token, user, nil
}

func (s *Service) ParseAccessToken(tokenString string) (*Claims, error) {
	claimsMap := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claimsMap, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.Auth.JWTSecret), nil
	})
	if err != nil {
		return nil, ErrInvalidToken
	}
	parsedClaims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	claims := &Claims{}
	if userID, ok := parsedClaims["user_id"].(float64); ok {
		claims.UserID = int64(userID)
	}
	if username, ok := parsedClaims["username"].(string); ok {
		claims.Username = username
	}
	if displayName, ok := parsedClaims["display_name"].(string); ok {
		claims.DisplayName = displayName
	}
	if role, ok := parsedClaims["role"].(string); ok {
		claims.Role = role
	}

	return claims, nil
}

func (s *Service) CurrentUser(ctx context.Context, claims *Claims) (*User, error) {
	if claims == nil {
		return nil, ErrInvalidCredentials
	}
	return s.repository.FindByID(ctx, claims.UserID)
}

func (s *Service) Refresh(ctx context.Context, tokenString string) (string, *User, error) {
	claims, err := s.ParseAccessToken(tokenString)
	if err != nil {
		return "", nil, err
	}
	user, err := s.CurrentUser(ctx, claims)
	if err != nil {
		return "", nil, ErrInvalidToken
	}
	if !user.IsActive {
		return "", nil, ErrInactiveUser
	}

	accessToken, err := s.issueAccessToken(user)
	if err != nil {
		return "", nil, err
	}

	if s.audit != nil {
		actorID := user.ID
		_ = s.audit.Log(ctx, audit.Entry{
			ActorType:  "user",
			ActorID:    &actorID,
			EventName:  "auth.refresh.success",
			EntityType: "users",
			EntityID:   &actorID,
		}, map[string]interface{}{"username": user.Username, "role": user.Role})
	}

	return accessToken, user, nil
}

func (s *Service) Logout(ctx context.Context, claims *Claims) error {
	if claims == nil {
		return ErrInvalidToken
	}
	if s.audit != nil {
		actorID := claims.UserID
		_ = s.audit.Log(ctx, audit.Entry{
			ActorType:  "user",
			ActorID:    &actorID,
			EventName:  "auth.logout",
			EntityType: "users",
			EntityID:   &actorID,
		}, map[string]interface{}{"username": claims.Username, "role": claims.Role})
	}
	return nil
}

func (s *Service) issueAccessToken(user *User) (string, error) {
	now := s.now().UTC()
	claims := jwt.MapClaims{
		"sub":          user.Username,
		"user_id":      user.ID,
		"username":     user.Username,
		"display_name": user.DisplayName,
		"role":         user.Role,
		"iat":          now.Unix(),
		"exp":          now.Add(s.config.Auth.AccessTokenTTL).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.Auth.JWTSecret))
}