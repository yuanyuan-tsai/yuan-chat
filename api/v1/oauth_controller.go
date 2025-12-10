package v1

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"yuan_chat/internal/dao"
	"yuan_chat/internal/dto/response"
	"yuan_chat/internal/model"
	oauthService "yuan_chat/internal/service/oauth"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/enum"
	"yuan_chat/pkg/util/random"
	"yuan_chat/pkg/zlog"

	"github.com/gin-gonic/gin"
)

// Server-side OAuth state store (in-memory, concurrent-safe, auto-expire)

type oauthStateEntry struct {
	createdAt time.Time
}

var (
	oauthStateStore   = make(map[string]oauthStateEntry)
	oauthStateMu      sync.Mutex
	oauthStateTTL     = 5 * time.Minute
	oauthStateCleanup sync.Once
)

// storeState saves the state in server memory.
func storeState(state string) {
	oauthStateMu.Lock()
	defer oauthStateMu.Unlock()
	oauthStateStore[state] = oauthStateEntry{createdAt: time.Now()}
	zlog.Info("Stored OAuth state server-side: " + state)

	// Start background cleaner once
	oauthStateCleanup.Do(func() {
		go cleanupExpiredStates()
	})
}

// validateAndConsumeState checks if state exists and is not expired; if valid, deletes it and returns true.
func validateAndConsumeState(state string) bool {
	oauthStateMu.Lock()
	defer oauthStateMu.Unlock()
	entry, ok := oauthStateStore[state]
	if !ok {
		zlog.Info("OAuth state not found in store: " + state)
		return false
	}
	if time.Since(entry.createdAt) > oauthStateTTL {
		delete(oauthStateStore, state)
		zlog.Info("OAuth state expired: " + state)
		return false
	}
	delete(oauthStateStore, state) // consume (prevent replay)
	zlog.Info("OAuth state validated and consumed: " + state)
	return true
}

// cleanupExpiredStates runs periodically to remove stale entries.
func cleanupExpiredStates() {
	ticker := time.NewTicker(1 * time.Minute)
	for range ticker.C {
		oauthStateMu.Lock()
		now := time.Now()
		for s, e := range oauthStateStore {
			if now.Sub(e.createdAt) > oauthStateTTL {
				delete(oauthStateStore, s)
			}
		}
		oauthStateMu.Unlock()
	}
}

// ---------------------------------------------------------------------------

func generateState(n int) string {
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return random.GetRandomStringWithDate(8)
	}
	return hex.EncodeToString(b)
}

func GoogleLogin(c *gin.Context) {
	state := generateState(16)
	storeState(state) // server-side store, no cookie needed

	authURL := oauthService.GetGoogleAuthURL(state)
	c.Redirect(http.StatusFound, authURL)
}

func GoogleCallback(c *gin.Context) {
	stateQuery := c.Query("state")
	zlog.Info("GoogleCallback called, state query: " + stateQuery)

	if !validateAndConsumeState(stateQuery) {
		JsonBack(c, -2, "state validation failed", nil)
		return
	}

	code := c.Query("code")
	if code == "" {
		JsonBack(c, -2, "code missing", nil)
		return
	}

	gu, err := oauthService.ExchangeCodeAndGetUser(c.Request.Context(), code)
	if err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}

	if !gu.VerifiedEmail {
		JsonBack(c, -2, "google email not verified", nil)
		return
	}

	var user model.UserInfo
	if res := dao.GormDB.Where("oauth_provider = ? AND provider_id = ?", "google", gu.ID).First(&user); res.Error == nil {
		// found by provider
	} else {
		// try find by email
		if gu.Email != "" {
			if res2 := dao.GormDB.Where("email = ?", gu.Email).First(&user); res2.Error == nil {
				// link account
				user.OauthProvider = "google"
				user.ProviderId = gu.ID
				user.ProviderAvatar = gu.Picture
				if res := dao.GormDB.Save(&user); res.Error != nil {
					zlog.Error(res.Error.Error())
				}
			} else {
				// create new user
				user = model.UserInfo{
					Uuid:           "U" + random.GetRandomStringWithDate(11),
					Nickname:       gu.Name,
					Telephone:      "",
					Email:          gu.Email,
					Avatar:         gu.Picture,
					OauthProvider:  "google",
					ProviderId:     gu.ID,
					ProviderAvatar: gu.Picture,
					CreatedAt:      time.Now(),
					IsAdmin:        0,
					Status:         enum.UserStatusNormal,
				}
				if res := dao.GormDB.Create(&user); res.Error != nil {
					zlog.Error(res.Error.Error())
					JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
					return
				}
			}
		} else {
			JsonBack(c, -2, "google email missing", nil)
			return
		}
	}

	resp := &response.LoginResponse{
		Uuid:      user.Uuid,
		Nickname:  user.Nickname,
		Telephone: user.Telephone,
		Email:     user.Email,
		Avatar:    user.Avatar,
		Gender:    user.Gender,
		Birthday:  user.Birthday,
		Signature: user.Signature,
		IsAdmin:   user.IsAdmin,
		Status:    user.Status,
	}
	year, month, day := user.CreatedAt.Date()
	resp.CreatedAt = fmt.Sprintf("%d.%d.%d", year, month, day)

	// Redirect to frontend handler with user info as query params.
	// Frontend will store user info and continue the login flow.
	frontend := "http://localhost:8080/oauth-redirect"
	redirectURL := fmt.Sprintf("%s?uuid=%s&email=%s&nickname=%s&avatar=%s",
		frontend,
		url.QueryEscape(user.Uuid),
		url.QueryEscape(user.Email),
		url.QueryEscape(user.Nickname),
		url.QueryEscape(user.Avatar),
	)
	c.Redirect(http.StatusFound, redirectURL)
}
