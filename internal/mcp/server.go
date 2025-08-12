package mcp

import (
	"fmt"
	"golang-confluence-linter/internal/config"
	"golang-confluence-linter/internal/confluence"
	"golang-confluence-linter/internal/git"
	"golang-confluence-linter/internal/linter"
	"golang.org/x/oauth2"
	"net/url"
)

type Server struct {
	confluenceClient *confluence.Client
	gitHandler       *git.Handler
	linter           *linter.GoLinter
}

func NewServer() *Server {
	return &Server{
		confluenceClient: confluence.NewClient(),
		gitHandler:       git.NewHandler(),
		linter:           linter.NewGoLinter(),
	}
}

type Request struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *Error      `json:"error,omitempty"`
}

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (s *Server) HandleRequest(request map[string]interface{}) map[string]interface{} {
	method, ok := request["method"].(string)
	if !ok {
		return s.errorResponse(request["id"], -32600, "Invalid Request")
	}

	switch method {
	case "initialize":
		return s.handleInitialize(request)
	case "tools/list":
		return s.handleToolsList(request)
	case "tools/call":
		return s.handleToolsCall(request)
	default:
		return s.errorResponse(request["id"], -32601, "Method not found")
	}
}

func (s *Server) handleInitialize(request map[string]interface{}) map[string]interface{} {
	result := map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities": map[string]interface{}{
			"tools": map[string]interface{}{},
		},
		"serverInfo": map[string]interface{}{
			"name":    "golang-confluence-linter",
			"version": "1.0.0",
		},
	}

	return map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      request["id"],
		"result":  result,
	}
}

func (s *Server) handleToolsList(request map[string]interface{}) map[string]interface{} {
	tools := []map[string]interface{}{
		{
			"name":        "list_confluence_urls",
			"description": "List all available predefined Confluence URLs for coding standards",
			"inputSchema": map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
				"required":   []string{},
			},
		},
		{
			"name":        "golang_confluence_lint",
			"description": "Analyze Go repository against Confluence coding standards (supports multiple documents)",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"repository_path": map[string]interface{}{
						"type":        "string",
						"description": "Local path to the Go repository to analyze",
					},
					"confluence_url_keys": map[string]interface{}{
						"type":        "array",
						"items":       map[string]string{"type": "string"},
						"description": "Array of predefined Confluence URL keys (e.g., ['go-standards', 'general-standards']). Use list_confluence_urls to see available keys.",
					},
					"confluence_url_key": map[string]interface{}{
						"type":        "string",
						"description": "Single predefined Confluence URL key (for backward compatibility). Alternative to confluence_url_keys.",
						"enum":        config.GetAvailableKeys(),
					},
					"confluence_urls": map[string]interface{}{
						"type":        "array",
						"items":       map[string]string{"type": "string"},
						"description": "Array of custom Confluence page URLs containing coding standards. Alternative to confluence_url_keys.",
					},
					"confluence_url": map[string]interface{}{
						"type":        "string",
						"description": "Single custom Confluence page URL (for backward compatibility). Alternative to confluence_urls.",
					},
					"confluence_token": map[string]interface{}{
						"type":        "string",
						"description": "Confluence API token (optional if OAuth2 is configured)",
					},
					"username": map[string]interface{}{
						"type":        "string",
						"description": "Confluence username (alternative to token)",
					},
					"password": map[string]interface{}{
						"type":        "string",
						"description": "Confluence password or API token (with username)",
					},
				},
				"required": []string{"repository_path"},
			},
		},
		{
			"name":        "oauth2_start",
			"description": "Start OAuth2 authentication flow for Confluence",
			"inputSchema": map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
				"required":   []string{},
			},
		},
		{
			"name":        "oauth2_complete",
			"description": "Complete OAuth2 authentication and get authorization code",
			"inputSchema": map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
				"required":   []string{},
			},
		},
	}

	return map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      request["id"],
		"result": map[string]interface{}{
			"tools": tools,
		},
	}
}

func (s *Server) handleToolsCall(request map[string]interface{}) map[string]interface{} {
	params, ok := request["params"].(map[string]interface{})
	if !ok {
		return s.errorResponse(request["id"], -32602, "Invalid params")
	}

	toolName, ok := params["name"].(string)
	if !ok {
		return s.errorResponse(request["id"], -32602, "Tool name required")
	}

	// URL 목록 조회 도구
	if toolName == "list_confluence_urls" {
		return s.handleListConfluenceURLs(request)
	}

	if toolName != "golang_confluence_lint" && toolName != "oauth2_start" && toolName != "oauth2_complete" {
		return s.errorResponse(request["id"], -32601, "Unknown tool")
	}

	// OAuth2 도구들은 main.go에서 처리하므로 여기서는 일반 도구만 처리
	if toolName == "oauth2_start" || toolName == "oauth2_complete" {
		return s.errorResponse(request["id"], -32000, "OAuth2 tools should be handled by integrated server")
	}

	arguments, ok := params["arguments"].(map[string]interface{})
	if !ok {
		return s.errorResponse(request["id"], -32602, "Arguments required")
	}

	return s.handleGolangConfluenceLint(request, arguments)
}

func (s *Server) performMultiDocumentLint(repositoryPath string, confluenceURLs []string, confluenceToken string) (string, error) {
	// 1. 로컬 레포지토리 검증 (한 번만)
	repoPath, cleanup, err := s.gitHandler.ValidateRepository(repositoryPath)
	if err != nil {
		return "", fmt.Errorf("failed to validate repository: %w", err)
	}
	defer cleanup()

	// 2. 모든 Confluence 문서에서 코딩 표준 수집 및 병합
	mergedStandards := &confluence.CodingStandards{}
	var documentSummary []string

	for i, url := range confluenceURLs {
		// URL에서 문서 키 찾기
		docKey := "Unknown"
		for key, configURL := range config.GetAllURLs() {
			if configURL == url {
				docKey = key
				break
			}
		}

		documentSummary = append(documentSummary, fmt.Sprintf("Document %d (%s): %s", i+1, docKey, url))

		// 각 문서에서 표준 가져오기
		standards, err := s.confluenceClient.GetCodingStandards(url, confluenceToken)
		if err != nil {
			// 하나의 문서 실패가 전체를 중단시키지 않도록 경고로 처리
			documentSummary[len(documentSummary)-1] += fmt.Sprintf(" [⚠️ Failed: %s]", err.Error())
			continue
		}

		if standards == nil {
			documentSummary[len(documentSummary)-1] += " [⚠️ No standards found]"
			continue
		}

		// 표준 수 계산
		standardsCount := len(standards.NamingConventions) + len(standards.FileStructure) +
			len(standards.Documentation) + len(standards.ErrorHandling) +
			len(standards.Testing) + len(standards.Performance) + len(standards.Security)

		// 표준 병합
		mergedStandards.NamingConventions = append(mergedStandards.NamingConventions, standards.NamingConventions...)
		mergedStandards.FileStructure = append(mergedStandards.FileStructure, standards.FileStructure...)
		mergedStandards.Documentation = append(mergedStandards.Documentation, standards.Documentation...)
		mergedStandards.ErrorHandling = append(mergedStandards.ErrorHandling, standards.ErrorHandling...)
		mergedStandards.Testing = append(mergedStandards.Testing, standards.Testing...)
		mergedStandards.Performance = append(mergedStandards.Performance, standards.Performance...)
		mergedStandards.Security = append(mergedStandards.Security, standards.Security...)

		documentSummary[len(documentSummary)-1] += fmt.Sprintf(" [✅ Success - %d standards extracted]", standardsCount)
	}

	// 중복 제거 (같은 표준이 여러 문서에서 나타날 수 있음)
	mergedStandards.NamingConventions = removeDuplicates(mergedStandards.NamingConventions)
	mergedStandards.FileStructure = removeDuplicates(mergedStandards.FileStructure)
	mergedStandards.Documentation = removeDuplicates(mergedStandards.Documentation)
	mergedStandards.ErrorHandling = removeDuplicates(mergedStandards.ErrorHandling)
	mergedStandards.Testing = removeDuplicates(mergedStandards.Testing)
	mergedStandards.Performance = removeDuplicates(mergedStandards.Performance)
	mergedStandards.Security = removeDuplicates(mergedStandards.Security)

	// 3. Go 코드 분석 및 lint
	lintResults, err := s.linter.AnalyzeRepository(repoPath, mergedStandards)
	if err != nil {
		return "", fmt.Errorf("failed to lint repository: %w", err)
	}

	// 4. 결과에 다중 문서 정보 추가
	documentInfo := "\n\n# 📚 Analyzed Confluence Documents\n\n"
	for _, summary := range documentSummary {
		documentInfo += fmt.Sprintf("- %s\n", summary)
	}
	documentInfo += fmt.Sprintf("\n**Total Documents Processed**: %d\n", len(confluenceURLs))
	documentInfo += fmt.Sprintf("**Total Standards Collected**: %d\n",
		len(mergedStandards.NamingConventions)+len(mergedStandards.FileStructure)+
			len(mergedStandards.Documentation)+len(mergedStandards.ErrorHandling)+
			len(mergedStandards.Testing)+len(mergedStandards.Performance)+
			len(mergedStandards.Security))

	return lintResults + documentInfo, nil
}

// removeDuplicates removes duplicate strings from a slice
func removeDuplicates(slice []string) []string {
	keys := make(map[string]bool)
	var result []string

	for _, item := range slice {
		if !keys[item] {
			keys[item] = true
			result = append(result, item)
		}
	}

	return result
}

func (s *Server) performLint(repositoryPath, confluenceURL, confluenceToken string) (string, error) {
	// 1. Confluence 문서에서 코딩 표준 가져오기 (OAuth2 자동 인증 사용)
	// confluenceToken이 비어있어도 OAuth2 토큰이 있으면 자동으로 사용됨
	standards, err := s.confluenceClient.GetCodingStandards(confluenceURL, confluenceToken)
	if err != nil {
		return "", fmt.Errorf("failed to get confluence standards: %w", err)
	}

	// 2. 로컬 레포지토리 검증
	repoPath, cleanup, err := s.gitHandler.ValidateRepository(repositoryPath)
	if err != nil {
		return "", fmt.Errorf("failed to validate repository: %w", err)
	}
	defer cleanup()

	// 3. Go 코드 분석 및 lint
	lintResults, err := s.linter.AnalyzeRepository(repoPath, standards)
	if err != nil {
		return "", fmt.Errorf("failed to lint repository: %w", err)
	}

	return lintResults, nil
}

func (s *Server) performLintWithOAuth2(repositoryPath, confluenceURL string, arguments map[string]interface{}) (string, error) {
	// OAuth2 파라미터 추출
	clientID, _ := arguments["oauth2_client_id"].(string)
	clientSecret, _ := arguments["oauth2_client_secret"].(string)
	redirectURL, _ := arguments["oauth2_redirect_url"].(string)
	accessToken, _ := arguments["oauth2_access_token"].(string)

	// OAuth2 설정이 있으면 OAuth2 클라이언트 사용
	if clientID != "" && clientSecret != "" {
		// 새로운 OAuth2 클라이언트 생성
		baseURL := extractBaseURL(confluenceURL)
		s.confluenceClient.SetupOAuth2(clientID, clientSecret, redirectURL, baseURL)

		// 액세스 토큰이 있으면 설정
		if accessToken != "" {
			token := &oauth2.Token{AccessToken: accessToken}
			s.confluenceClient.SetToken(token)
		} else {
			// OAuth2 인증 URL 반환
			authURL := s.confluenceClient.GetAuthURL("state123")
			return fmt.Sprintf("OAuth2 authentication required. Please visit: %s", authURL), nil
		}
	}

	// 1. Confluence 문서에서 코딩 표준 가져오기
	standards, err := s.confluenceClient.GetCodingStandards(confluenceURL, "")
	if err != nil {
		return "", fmt.Errorf("failed to get confluence standards: %w", err)
	}

	// 2. 로컬 레포지토리 검증
	repoPath, cleanup, err := s.gitHandler.ValidateRepository(repositoryPath)
	if err != nil {
		return "", fmt.Errorf("failed to validate repository: %w", err)
	}
	defer cleanup()

	// 3. Go 코드 분석 및 lint
	lintResults, err := s.linter.AnalyzeRepository(repoPath, standards)
	if err != nil {
		return "", fmt.Errorf("failed to lint repository: %w", err)
	}

	return lintResults, nil
}

func extractBaseURL(fullURL string) string {
	if parsed, err := url.Parse(fullURL); err == nil {
		return fmt.Sprintf("%s://%s", parsed.Scheme, parsed.Host)
	}
	return ""
}

func (s *Server) errorResponse(id interface{}, code int, message string) map[string]interface{} {
	return map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"error": map[string]interface{}{
			"code":    code,
			"message": message,
		},
	}
}

// handleListConfluenceURLs returns the list of predefined Confluence URLs
func (s *Server) handleListConfluenceURLs(request map[string]interface{}) map[string]interface{} {
	allURLs := config.GetAllURLs()

	// Format the URLs for display
	var urlList string
	urlList += "📋 Available Confluence URLs for Coding Standards:\n\n"

	for key, url := range allURLs {
		urlList += fmt.Sprintf("🔗 **%s**\n   %s\n\n", key, url)
	}

	urlList += "💡 Usage:\n"
	urlList += "   Use the key (e.g., 'go-standards') with the confluence_url_key parameter\n"
	urlList += "   Example: golang_confluence_lint with confluence_url_key: 'go-standards'"

	return map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      request["id"],
		"result": map[string]interface{}{
			"content": []map[string]interface{}{
				{
					"type": "text",
					"text": urlList,
				},
			},
		},
	}
}

// handleGolangConfluenceLint processes the main linting functionality with multiple document support
func (s *Server) handleGolangConfluenceLint(request map[string]interface{}, arguments map[string]interface{}) map[string]interface{} {
	// Repository path is required
	repositoryPath, ok := arguments["repository_path"].(string)
	if !ok {
		return s.errorResponse(request["id"], -32602, "repository_path required")
	}

	// Collect all Confluence URLs from various sources
	var confluenceURLs []string

	// 1. Check for multiple URL keys (preferred method)
	if urlKeys, hasKeys := arguments["confluence_url_keys"]; hasKeys {
		if keysArray, ok := urlKeys.([]interface{}); ok {
			for _, keyInterface := range keysArray {
				if key, ok := keyInterface.(string); ok {
					if url, exists := config.GetURLByKey(key); exists {
						confluenceURLs = append(confluenceURLs, url)
					} else {
						availableKeys := config.GetAvailableKeys()
						return s.errorResponse(request["id"], -32602,
							fmt.Sprintf("Invalid confluence_url_key '%s'. Available keys: %v", key, availableKeys))
					}
				}
			}
		}
	}

	// 2. Check for single URL key (backward compatibility)
	if len(confluenceURLs) == 0 {
		if urlKey, hasKey := arguments["confluence_url_key"].(string); hasKey && urlKey != "" {
			if url, exists := config.GetURLByKey(urlKey); exists {
				confluenceURLs = append(confluenceURLs, url)
			} else {
				availableKeys := config.GetAvailableKeys()
				return s.errorResponse(request["id"], -32602,
					fmt.Sprintf("Invalid confluence_url_key '%s'. Available keys: %v", urlKey, availableKeys))
			}
		}
	}

	// 3. Check for multiple direct URLs
	if len(confluenceURLs) == 0 {
		if urls, hasURLs := arguments["confluence_urls"]; hasURLs {
			if urlsArray, ok := urls.([]interface{}); ok {
				for _, urlInterface := range urlsArray {
					if url, ok := urlInterface.(string); ok && url != "" {
						confluenceURLs = append(confluenceURLs, url)
					}
				}
			}
		}
	}

	// 4. Check for single direct URL (backward compatibility)
	if len(confluenceURLs) == 0 {
		if directURL, hasURL := arguments["confluence_url"].(string); hasURL && directURL != "" {
			confluenceURLs = append(confluenceURLs, directURL)
		}
	}

	// 5. Default to basic go standards if no URLs provided
	if len(confluenceURLs) == 0 {
		// 기본으로 go-standards-1과 go-standards-2 사용
		defaultKeys := []string{"go-standards-1", "go-standards-2"}
		for _, key := range defaultKeys {
			if url, exists := config.GetURLByKey(key); exists {
				confluenceURLs = append(confluenceURLs, url)
			}
		}

		if len(confluenceURLs) == 0 {
			return s.errorResponse(request["id"], -32602,
				"No Confluence URLs provided and default standards not found")
		}
	}

	confluenceToken, _ := arguments["confluence_token"].(string)

	// Process multiple documents and merge standards
	result, err := s.performMultiDocumentLint(repositoryPath, confluenceURLs, confluenceToken)
	if err != nil {
		return s.errorResponse(request["id"], -32000, fmt.Sprintf("Multi-document lint failed: %v", err))
	}

	return map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      request["id"],
		"result": map[string]interface{}{
			"content": []map[string]interface{}{
				{
					"type": "text",
					"text": result,
				},
			},
		},
	}
}

func (s *Server) handleOAuth2Auth(request map[string]interface{}, arguments map[string]interface{}) map[string]interface{} {
	clientID, ok := arguments["client_id"].(string)
	if !ok {
		return s.errorResponse(request["id"], -32602, "client_id required")
	}

	clientSecret, ok := arguments["client_secret"].(string)
	if !ok {
		return s.errorResponse(request["id"], -32602, "client_secret required")
	}

	redirectURL, ok := arguments["redirect_url"].(string)
	if !ok {
		return s.errorResponse(request["id"], -32602, "redirect_url required")
	}

	baseURL, ok := arguments["base_url"].(string)
	if !ok {
		return s.errorResponse(request["id"], -32602, "base_url required")
	}

	// OAuth2 클라이언트 설정
	s.confluenceClient.SetupOAuth2(clientID, clientSecret, redirectURL, baseURL)

	// 인증 URL 생성
	authURL := s.confluenceClient.GetAuthURL("state123")

	return map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      request["id"],
		"result": map[string]interface{}{
			"content": []map[string]interface{}{
				{
					"type": "text",
					"text": fmt.Sprintf("Please visit this URL to authorize the application:\n\n%s\n\nAfter authorization, you will receive an authorization code. Use this code with the golang_confluence_lint tool by setting the oauth2_access_token parameter.", authURL),
				},
			},
		},
	}
}
