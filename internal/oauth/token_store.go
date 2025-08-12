package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
)

// TokenStore는 OAuth2 토큰을 메모리에 저장하고 관리합니다
type TokenStore struct {
	token *oauth2.Token
	mutex sync.RWMutex
}

var globalTokenStore = &TokenStore{}

// GetTokenStore returns the global token store instance
func GetTokenStore() *TokenStore {
	return globalTokenStore
}

// SetToken stores the OAuth2 token
func (ts *TokenStore) SetToken(token *oauth2.Token) {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()
	ts.token = token
}

// GetToken retrieves the stored OAuth2 token
func (ts *TokenStore) GetToken() *oauth2.Token {
	ts.mutex.RLock()
	defer ts.mutex.RUnlock()
	return ts.token
}

// IsValid checks if the stored token is valid and not expired
func (ts *TokenStore) IsValid() bool {
	ts.mutex.RLock()
	defer ts.mutex.RUnlock()

	if ts.token == nil {
		return false
	}

	return ts.token.Valid()
}

// ExchangeCodeForToken exchanges authorization code for access token
func ExchangeCodeForToken(authCode string) (*oauth2.Token, error) {
	// Atlassian OAuth2 token endpoint
	tokenURL := "https://auth.atlassian.com/oauth/token"

	// OAuth2 앱 설정 (실제로는 환경변수나 설정파일에서 가져와야 함)
	clientID := "QrBZcv595dwra8X11UccTeFwZjNMqTuz"
	clientSecret := os.Getenv("OAUTH2_CLIENT_SECRET") // 환경변수에서 가져오기
	redirectURI := "http://localhost:3000/oauth/callback"

	if clientSecret == "" {
		return nil, fmt.Errorf("OAUTH2_CLIENT_SECRET environment variable not set")
	}

	// Token exchange 요청 데이터
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	data.Set("code", authCode)
	data.Set("redirect_uri", redirectURI)

	// HTTP 요청 생성
	req, err := http.NewRequest("POST", tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	// HTTP 클라이언트로 요청 실행
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code for token: %w", err)
	}
	defer resp.Body.Close()

	// 응답 읽기
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token exchange failed with status %d: %s", resp.StatusCode, string(body))
	}

	// OAuth2 토큰 파싱
	var tokenResponse struct {
		AccessToken  string `json:"access_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int    `json:"expires_in"`
		RefreshToken string `json:"refresh_token"`
		Scope        string `json:"scope"`
	}

	if err := json.Unmarshal(body, &tokenResponse); err != nil {
		return nil, fmt.Errorf("failed to parse token response: %w", err)
	}

	// OAuth2 토큰 객체 생성
	token := &oauth2.Token{
		AccessToken:  tokenResponse.AccessToken,
		TokenType:    tokenResponse.TokenType,
		RefreshToken: tokenResponse.RefreshToken,
	}

	if tokenResponse.ExpiresIn > 0 {
		token.Expiry = time.Now().Add(time.Duration(tokenResponse.ExpiresIn) * time.Second)
	}

	return token, nil
}

// GetAuthenticatedHTTPClient returns an HTTP client with OAuth2 authentication
func (ts *TokenStore) GetAuthenticatedHTTPClient() *http.Client {
	ts.mutex.RLock()
	defer ts.mutex.RUnlock()

	if ts.token == nil {
		return &http.Client{}
	}

	// OAuth2 설정
	config := &oauth2.Config{
		ClientID:     "QrBZcv595dwra8X11UccTeFwZjNMqTuz",
		ClientSecret: os.Getenv("OAUTH2_CLIENT_SECRET"),
		Endpoint: oauth2.Endpoint{
			TokenURL: "https://auth.atlassian.com/oauth/token",
		},
	}

	return config.Client(context.Background(), ts.token)
}
