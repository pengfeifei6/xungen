package wx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/local/pdd-detection-backend/internal/config"
)

type Client struct {
	appID       string
	secret      string
	mock        bool
	mockOpenID  string
	mockUnionID string
	httpClient  *http.Client
}

type Session struct {
	OpenID     string
	UnionID    string
	SessionKey string
}

type code2SessionResponse struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

func NewClient(cfg config.WXConfig) *Client {
	return &Client{
		appID:       cfg.AppID,
		secret:      cfg.Secret,
		mock:        cfg.Mock || cfg.AppID == "" || cfg.Secret == "",
		mockOpenID:  cfg.MockOpenID,
		mockUnionID: cfg.MockUnionID,
		httpClient: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

func (c *Client) Code2Session(ctx context.Context, code string) (*Session, error) {
	if code == "" {
		return nil, errors.New("微信登录 code 不能为空")
	}

	if c.mock {
		openid := c.mockOpenID
		if openid == "" {
			openid = "mock_local_wechat_user"
		}
		return &Session{
			OpenID:     openid,
			UnionID:    c.mockUnionID,
			SessionKey: "mock-session-key",
		}, nil
	}

	query := url.Values{}
	query.Set("appid", c.appID)
	query.Set("secret", c.secret)
	query.Set("js_code", code)
	query.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.weixin.qq.com/sns/jscode2session?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var payload code2SessionResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	if payload.ErrCode != 0 {
		return nil, fmt.Errorf("微信登录失败: %s", payload.ErrMsg)
	}
	if payload.OpenID == "" {
		return nil, errors.New("微信登录未返回 openid")
	}

	return &Session{
		OpenID:     payload.OpenID,
		UnionID:    payload.UnionID,
		SessionKey: payload.SessionKey,
	}, nil
}
