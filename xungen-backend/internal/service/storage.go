package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/local/pdd-detection-backend/internal/config"
	"github.com/local/pdd-detection-backend/internal/dto"
	randutil "github.com/local/pdd-detection-backend/pkg/crypto"
	filevalidator "github.com/local/pdd-detection-backend/pkg/validator"
)

type StorageService struct {
	cfg config.Config
}

func NewStorageService(cfg *config.Config) *StorageService {
	return &StorageService{cfg: *cfg}
}

func (s *StorageService) Sign(req dto.OssSignRequest, publicBaseURL string) (*dto.OssSignResponse, error) {
	scene := strings.TrimSpace(req.Scene)
	filename := filevalidator.CleanFilename(req.Filename)
	ext, ok := filevalidator.ValidateUpload(scene, filename)
	if !ok {
		return nil, ErrBadRequest
	}

	randomName, err := randutil.Hex(12)
	if err != nil {
		return nil, err
	}

	objectKey := path.Join(scene, time.Now().Format("2006/01/02"), randomName+ext)
	expires := time.Now().Add(s.cfg.Storage.PresignTTL).Unix()
	token := s.signToken(objectKey, expires)
	baseURL := strings.TrimRight(publicBaseURL, "/")
	if baseURL == "" {
		baseURL = s.cfg.Server.PublicBaseURL
	}

	uploadURL := fmt.Sprintf("%s/api/v1/oss/local-upload?key=%s&expires=%d&token=%s",
		baseURL,
		url.QueryEscape(objectKey),
		expires,
		url.QueryEscape(token),
	)
	fileURL := fmt.Sprintf("%s%s/%s",
		baseURL,
		strings.TrimRight(s.cfg.Storage.URLPrefix, "/"),
		objectKey,
	)

	return &dto.OssSignResponse{
		UploadURL:   uploadURL,
		FileURL:     fileURL,
		ResourceURL: fileURL,
		Headers:     map[string]string{},
		FormData:    map[string]string{},
	}, nil
}

func (s *StorageService) VerifyLocalUpload(key string, expires int64, token string) bool {
	if key == "" || token == "" || time.Now().Unix() > expires {
		return false
	}
	expected := s.signToken(key, expires)
	return hmac.Equal([]byte(expected), []byte(token))
}

func (s *StorageService) LocalPathForKey(key string) (string, bool) {
	key = strings.TrimPrefix(path.Clean("/"+key), "/")
	if key == "." || strings.HasPrefix(key, "../") {
		return "", false
	}
	return filepath.Join(s.cfg.Storage.LocalDir, filepath.FromSlash(key)), true
}

func (s *StorageService) signToken(key string, expires int64) string {
	mac := hmac.New(sha256.New, []byte(s.cfg.Storage.TokenSecret))
	_, _ = mac.Write([]byte(fmt.Sprintf("%s:%d", key, expires)))
	return hex.EncodeToString(mac.Sum(nil))
}
