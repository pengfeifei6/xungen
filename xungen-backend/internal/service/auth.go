package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/local/pdd-detection-backend/internal/auth"
	"github.com/local/pdd-detection-backend/internal/config"
	"github.com/local/pdd-detection-backend/internal/dto"
	"github.com/local/pdd-detection-backend/internal/model"
	"github.com/local/pdd-detection-backend/internal/repository"
	"github.com/local/pdd-detection-backend/internal/wx"
)

type AuthService struct {
	repo   *repository.Repository
	wx     *wx.Client
	tokens *auth.TokenManager
	admin  config.AdminConfig
}

func NewAuthService(repo *repository.Repository, wxClient *wx.Client, tokens *auth.TokenManager, admin config.AdminConfig) *AuthService {
	return &AuthService{
		repo:   repo,
		wx:     wxClient,
		tokens: tokens,
		admin:  admin,
	}
}

func (s *AuthService) EnsureAdmin() error {
	if !s.admin.Enabled {
		return nil
	}

	username := strings.ToLower(strings.TrimSpace(s.admin.Username))
	password := strings.TrimSpace(s.admin.Password)
	nickname := strings.TrimSpace(s.admin.Nickname)
	if username == "" || password == "" {
		return nil
	}
	if nickname == "" {
		nickname = "管理员"
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}

	user, err := s.repo.FindUserByUsername(username)
	if err != nil {
		return err
	}
	if user == nil {
		user = &model.User{
			OpenID:       internalOpenID(username),
			Username:     username,
			PasswordHash: hash,
			Nickname:     nickname,
			Role:         "admin",
		}
		return s.repo.SaveUser(user)
	}

	user.Username = username
	user.PasswordHash = hash
	user.Nickname = nickname
	user.Role = "admin"
	if user.OpenID == "" {
		user.OpenID = internalOpenID(username)
	}
	return s.repo.SaveUser(user)
}

func (s *AuthService) Login(ctx context.Context, code string) (*dto.LoginResponse, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, ErrBadRequest
	}

	session, err := s.wx.Code2Session(ctx, code)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.FindUserByOpenID(session.OpenID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		user = &model.User{
			OpenID:   session.OpenID,
			UnionID:  session.UnionID,
			Nickname: "微信用户",
			Avatar:   "",
		}
		if err := s.repo.SaveUser(user); err != nil {
			return nil, err
		}
	} else if session.UnionID != "" && user.UnionID == "" {
		user.UnionID = session.UnionID
		if err := s.repo.SaveUser(user); err != nil {
			return nil, err
		}
	}

	token, err := s.tokens.Sign(user)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		Token: token,
		User:  dto.UserFromModel(user, true),
	}, nil
}

func (s *AuthService) LoginWithPassword(username string, password string) (*dto.LoginResponse, error) {
	if !s.admin.Enabled {
		return nil, ErrForbidden
	}

	username = strings.ToLower(strings.TrimSpace(username))
	password = strings.TrimSpace(password)
	if username == "" || password == "" {
		return nil, ErrBadRequest
	}

	user, err := s.repo.FindUserByUsername(username)
	if err != nil {
		return nil, err
	}
	if user == nil || user.PasswordHash == "" || !auth.VerifyPassword(user.PasswordHash, password) {
		return nil, ErrUnauthorized
	}

	token, err := s.tokens.Sign(user)
	if err != nil {
		return nil, err
	}
	return &dto.LoginResponse{
		Token: token,
		User:  dto.UserFromModel(user, false),
	}, nil
}

func (s *AuthService) UpdateProfile(userID uint64, nickname string, avatar string) (*dto.UserDTO, error) {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUnauthorized
	}

	nickname = strings.TrimSpace(nickname)
	avatar = strings.TrimSpace(avatar)
	if nickname == "" && avatar == "" {
		return nil, ErrBadRequest
	}
	if nickname != "" {
		user.Nickname = nickname
	}
	if avatar != "" {
		user.Avatar = avatar
	}
	if err := s.repo.SaveUser(user); err != nil {
		return nil, err
	}

	result := dto.UserFromModel(user, false)
	return &result, nil
}

func internalOpenID(username string) string {
	sum := sha256.Sum256([]byte(username))
	return "password_" + hex.EncodeToString(sum[:])[:24]
}
