package confluence

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang-confluence-linter/internal/oauth"
	"golang.org/x/oauth2"
)

type Client struct {
	httpClient  *http.Client
	oauthConfig *oauth2.Config
	token       *oauth2.Token
	baseURL     string
}

type CodingStandards struct {
	NamingConventions []string `json:"naming_conventions"`
	FileStructure     []string `json:"file_structure"`
	Documentation     []string `json:"documentation"`
	ErrorHandling     []string `json:"error_handling"`
	Testing           []string `json:"testing"`
	Performance       []string `json:"performance"`
	Security          []string `json:"security"`
}

type AuthConfig struct {
	ClientID     string   `json:"client_id"`
	ClientSecret string   `json:"client_secret"`
	RedirectURL  string   `json:"redirect_url"`
	Scopes       []string `json:"scopes"`
	BaseURL      string   `json:"base_url"`
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{},
	}
}

func NewClientWithOAuth2(config AuthConfig) *Client {
	oauthConfig := &oauth2.Config{
		ClientID:     config.ClientID,
		ClientSecret: config.ClientSecret,
		RedirectURL:  config.RedirectURL,
		Scopes:       config.Scopes,
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://auth.atlassian.com/oauth/authorize",
			TokenURL: "https://auth.atlassian.com/oauth/token",
		},
	}

	return &Client{
		oauthConfig: oauthConfig,
		baseURL:     config.BaseURL,
	}
}

func (c *Client) SetupOAuth2(clientID, clientSecret, redirectURL, baseURL string) {
	c.oauthConfig = &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"read:confluence-content.all", "read:confluence-space.summary"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://auth.atlassian.com/oauth/authorize",
			TokenURL: "https://auth.atlassian.com/oauth/token",
		},
	}
	c.baseURL = baseURL
}

func (c *Client) GetAuthURL(state string) string {
	if c.oauthConfig == nil {
		return ""
	}
	return c.oauthConfig.AuthCodeURL(state)
}

func (c *Client) ExchangeCodeForToken(ctx context.Context, code string) (*oauth2.Token, error) {
	if c.oauthConfig == nil {
		return nil, fmt.Errorf("OAuth2 config not set")
	}

	token, err := c.oauthConfig.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code for token: %w", err)
	}

	c.token = token
	c.httpClient = c.oauthConfig.Client(ctx, token)

	return token, nil
}

func (c *Client) SetToken(token *oauth2.Token) {
	c.token = token
	if c.oauthConfig != nil {
		c.httpClient = c.oauthConfig.Client(context.Background(), token)
	}
}

func (c *Client) GetCodingStandards(confluenceURL, token string) (*CodingStandards, error) {
	// URL에서 페이지 ID 추출
	pageID, baseURL, err := c.extractPageInfo(confluenceURL)
	if err != nil {
		return nil, fmt.Errorf("failed to extract page info: %w", err)
	}

	// Confluence REST API를 통해 페이지 내용 가져오기
	apiURL := fmt.Sprintf("%s/rest/api/content/%s?expand=body.storage", baseURL, pageID)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 인증 방식 선택 (OAuth2 > 전역 토큰 > 파라미터 토큰 > 환경변수)
	tokenStore := oauth.GetTokenStore()

	if tokenStore.IsValid() {
		// 1. 전역 OAuth2 토큰 사용 (최고 우선순위)
		log.Printf("🎉 Using stored OAuth2 token for authentication")
		authClient := tokenStore.GetAuthenticatedHTTPClient()
		resp, err := authClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to make OAuth2 request: %w", err)
		}
		defer resp.Body.Close()

		return c.processResponse(resp)

	} else if c.token != nil && c.httpClient != nil {
		// 2. 인스턴스 OAuth2 토큰 사용
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to make OAuth2 request: %w", err)
		}
		defer resp.Body.Close()

		return c.processResponse(resp)

	} else {
		// 3. Bearer 토큰 방식 (파라미터 > 환경변수)
		if token == "" {
			token = os.Getenv("CONFLUENCE_TOKEN")
		}

		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
			log.Printf("🔑 Using Bearer token for authentication")
		} else {
			log.Printf("⚠️ No authentication token provided - attempting unauthenticated request")
		}

		req.Header.Set("Accept", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to make request: %w", err)
		}
		defer resp.Body.Close()

		return c.processResponse(resp)
	}
}

func (c *Client) processResponse(resp *http.Response) (*CodingStandards, error) {
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status: %d, body: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var response struct {
		Body struct {
			Storage struct {
				Value string `json:"value"`
			} `json:"storage"`
		} `json:"body"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// HTML 내용에서 코딩 표준 추출
	standards, err := c.parseStandards(response.Body.Storage.Value)
	if err != nil {
		return nil, fmt.Errorf("failed to parse standards: %w", err)
	}

	return standards, nil
}

func (c *Client) extractPageInfo(confluenceURL string) (pageID, baseURL string, err error) {
	parsedURL, err := url.Parse(confluenceURL)
	if err != nil {
		return "", "", err
	}

	// 페이지 ID 추출 패턴들
	patterns := []string{
		"/pages/(\\d+)/",         // /pages/123456/
		"pageId=(\\d+)",          // pageId=123456
		"/display/[^/]+/([^/]+)", // /display/SPACE/PageTitle
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(confluenceURL)
		if len(matches) > 1 {
			pageID = matches[1]
			break
		}
	}

	if pageID == "" {
		return "", "", fmt.Errorf("could not extract page ID from URL")
	}

	baseURL = fmt.Sprintf("%s://%s", parsedURL.Scheme, parsedURL.Host)
	return pageID, baseURL, nil
}

func (c *Client) parseStandards(htmlContent string) (*CodingStandards, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return nil, err
	}

	standards := &CodingStandards{}

	// 각 섹션별로 표준 추출
	c.extractSection(doc, "naming", &standards.NamingConventions)
	c.extractSection(doc, "file structure", &standards.FileStructure)
	c.extractSection(doc, "documentation", &standards.Documentation)
	c.extractSection(doc, "error", &standards.ErrorHandling)
	c.extractSection(doc, "test", &standards.Testing)
	c.extractSection(doc, "performance", &standards.Performance)
	c.extractSection(doc, "security", &standards.Security)

	return standards, nil
}

func (c *Client) extractSection(doc *goquery.Document, sectionName string, target *[]string) {
	// 헤딩이나 섹션 제목에서 해당 키워드 찾기
	doc.Find("h1, h2, h3, h4, h5, h6, strong, b").Each(func(i int, s *goquery.Selection) {
		text := strings.ToLower(s.Text())
		if strings.Contains(text, sectionName) {
			// 해당 섹션 다음의 리스트나 단락 찾기
			found := false
			s.Parent().NextAll().Each(func(j int, next *goquery.Selection) {
				if found {
					return
				}
				if next.Is("ul, ol") {
					next.Find("li").Each(func(k int, li *goquery.Selection) {
						item := strings.TrimSpace(li.Text())
						if item != "" {
							*target = append(*target, item)
						}
					})
					found = true // 첫 번째 리스트만 처리
				} else if next.Is("p") {
					text := strings.TrimSpace(next.Text())
					if text != "" && !strings.Contains(strings.ToLower(text), "example") {
						*target = append(*target, text)
					}
				} else if next.Is("h1, h2, h3, h4, h5, h6") {
					found = true // 다음 헤딩을 만나면 중단
				}
			})
		}
	})

	// 기본 Go 코딩 표준 추가 (Confluence에서 찾지 못한 경우)
	if len(*target) == 0 {
		c.addDefaultStandards(sectionName, target)
	}
}

func (c *Client) addDefaultStandards(sectionName string, target *[]string) {
	switch sectionName {
	case "naming":
		*target = append(*target,
			"Use camelCase for variable and function names",
			"Use PascalCase for exported functions and types",
			"Use ALL_CAPS for constants",
			"Package names should be lowercase and concise",
		)
	case "file structure":
		*target = append(*target,
			"Group related functionality in the same package",
			"Keep main packages minimal",
			"Use internal/ for private packages",
			"Organize imports: standard library, third-party, local",
		)
	case "documentation":
		*target = append(*target,
			"Document all exported functions and types",
			"Use // for single-line comments",
			"Start comments with the name being documented",
			"Write package documentation in doc.go",
		)
	case "error":
		*target = append(*target,
			"Handle all errors explicitly",
			"Use errors.New() or fmt.Errorf() for creating errors",
			"Don't ignore errors with blank identifier",
			"Wrap errors with additional context when appropriate",
		)
	case "test":
		*target = append(*target,
			"Write tests for all public functions",
			"Use table-driven tests where appropriate",
			"Test file names should end with _test.go",
			"Use testify for assertions when needed",
		)
	case "performance":
		*target = append(*target,
			"Avoid premature optimization",
			"Use sync.Pool for frequently allocated objects",
			"Prefer value types over pointers when possible",
			"Use buffered channels when appropriate",
		)
	case "security":
		*target = append(*target,
			"Validate all input parameters",
			"Use context.Context for cancellation",
			"Avoid hardcoded credentials",
			"Use crypto/rand for random numbers",
		)
	}
}
