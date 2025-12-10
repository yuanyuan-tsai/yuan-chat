package oauth

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"yuan_chat/internal/config"
	"yuan_chat/pkg/zlog"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var googleOauthConfig *oauth2.Config

func init() {
	cfg := config.GetConfig().GoogleOAuthConfig
	googleOauthConfig = &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Scopes: []string{
			"openid",
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}
}

// GetGoogleAuthURL generates the Google OAuth2 authentication URL
func GetGoogleAuthURL(state string) string {
	return googleOauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

func ExchangeCodeAndGetUser(ctx context.Context, code string) (*GoogleUserInfo, error) {
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	token, err := googleOauthConfig.Exchange(cctx, code)
	if err != nil {
		zlog.Error("google oauth exchange error: " + err.Error())
		return nil, err
	}

	client := googleOauthConfig.Client(cctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		zlog.Error("google oauth get userinfo error: " + err.Error())
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var gu GoogleUserInfo
	if err := json.Unmarshal(b, &gu); err != nil {
		zlog.Error("google oauth decode userinfo error: " + err.Error())
		return nil, err
	}

	return &gu, nil
}
