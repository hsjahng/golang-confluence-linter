package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"golang-confluence-linter/internal/mcp"
	"golang-confluence-linter/internal/oauth"
)

type IntegratedMCPServer struct {
	mcpHandler    *mcp.Server
	httpServer    *http.Server
	authCodeChan  chan string
	mutex         sync.Mutex
	serverStarted bool
}

func main() {
	server := &IntegratedMCPServer{
		mcpHandler:   mcp.NewServer(),
		authCodeChan: make(chan string, 1),
	}

	// HTTP 서버를 백그라운드에서 시작
	go server.ensureHTTPServer()

	// MCP 프로토콜 처리 (stdin/stdout)
	server.handleMCPRequests()
}

func (s *IntegratedMCPServer) ensureHTTPServer() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.serverStarted {
		return
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/callback", s.handleOAuthCallback)
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/", s.handleRoot)

	s.httpServer = &http.Server{
		Addr:    ":3000",
		Handler: mux,
	}

	s.serverStarted = true
	log.Printf("🔗 OAuth2 callback server ready on http://localhost:3000")

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("HTTP server error: %v", err)
	}
}

func (s *IntegratedMCPServer) handleRoot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, `
<!DOCTYPE html>
<html>
<head>
    <title>MCP OAuth2 Server</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; text-align: center; }
        .info { color: blue; background: #e7f3ff; padding: 20px; border-radius: 10px; }
    </style>
</head>
<body>
    <div class="info">
        <h1>🔐 MCP OAuth2 Integration Server</h1>
        <p>This server handles OAuth2 callbacks for the MCP Golang Confluence Linter.</p>
        <p><strong>Callback URL:</strong> <code>http://localhost:3000/oauth/callback</code></p>
        <p>Server Status: <span style="color: green;">✅ Ready</span></p>
    </div>
</body>
</html>`)
}

func (s *IntegratedMCPServer) handleOAuthCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	errorParam := r.URL.Query().Get("error")

	log.Printf("📨 OAuth callback: code=%s, state=%s, error=%s",
		maskString(code), state, errorParam)

	if errorParam != "" {
		s.sendErrorPage(w, errorParam, r.URL.Query().Get("error_description"))
		return
	}

	if code != "" {
		select {
		case s.authCodeChan <- code:
			log.Printf("✅ Authorization code stored")
		default:
			log.Printf("⚠️ Authorization code channel full, replacing...")
			select {
			case <-s.authCodeChan:
			default:
			}
			s.authCodeChan <- code
		}
	}

	s.sendSuccessPage(w, code)
}

func (s *IntegratedMCPServer) sendSuccessPage(w http.ResponseWriter, code string) {
	w.Header().Set("Content-Type", "text/html")
	maskedCode := maskString(code)
	fmt.Fprintf(w, `
<!DOCTYPE html>
<html>
<head>
    <title>OAuth2 Success</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; text-align: center; }
        .success { color: green; background: #efe; padding: 20px; border-radius: 10px; margin: 20px 0; }
        .code { background: #f5f5f5; padding: 10px; font-family: monospace; border-radius: 5px; }
    </style>
</head>
<body>
    <div class="success">
        <h1>✅ OAuth2 Authorization Successful!</h1>
        <p>Authorization code received: <span class="code">%s...</span></p>
        <p><strong>You can close this window.</strong></p>
        <p>The MCP server has received your authorization code.</p>
    </div>
    <div>
        <h3>📝 Next Steps:</h3>
        <ol style="text-align: left; max-width: 600px; margin: 0 auto;">
            <li>Return to your MCP client</li>
            <li>Call the <code>oauth2_complete</code> tool to get your access token</li>
            <li>Use the access token with the <code>golang_confluence_lint</code> tool</li>
        </ol>
    </div>
</body>
</html>`, maskedCode)
}

func (s *IntegratedMCPServer) sendErrorPage(w http.ResponseWriter, error, description string) {
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `
<!DOCTYPE html>
<html>
<head>
    <title>OAuth2 Error</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; text-align: center; }
        .error { color: red; background: #fee; padding: 20px; border-radius: 10px; }
    </style>
</head>
<body>
    <div class="error">
        <h1>❌ OAuth2 Error</h1>
        <p><strong>Error:</strong> %s</p>
        <p><strong>Description:</strong> %s</p>
        <p>Please check your OAuth2 configuration and try again.</p>
    </div>
</body>
</html>`, error, description)
}

func (s *IntegratedMCPServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	status := map[string]interface{}{
		"status":         "healthy",
		"oauth_callback": "ready",
		"timestamp":      time.Now().Unix(),
	}
	json.NewEncoder(w).Encode(status)
}

func (s *IntegratedMCPServer) handleMCPRequests() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()

		var request map[string]interface{}
		if err := json.Unmarshal([]byte(line), &request); err != nil {
			log.Printf("Error parsing JSON: %v", err)
			continue
		}

		// 입력 검증: id 필드 확인
		if request["id"] == nil {
			log.Printf("Warning: Request ID is null, setting default")
			request["id"] = "default-id"
		}

		// OAuth2 관련 요청인지 확인
		if s.isOAuthRequest(request) {
			response := s.handleOAuthRequest(request)
			s.sendResponse(response)
		} else {
			// 기존 MCP 요청 처리
			response := s.mcpHandler.HandleRequest(request)
			s.sendResponse(response)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading input: %v", err)
	}
}

func (s *IntegratedMCPServer) isOAuthRequest(request map[string]interface{}) bool {
	if method, ok := request["method"].(string); ok {
		if method == "tools/call" {
			if params, ok := request["params"].(map[string]interface{}); ok {
				if name, ok := params["name"].(string); ok {
					return name == "oauth2_start" || name == "oauth2_complete"
				}
			}
		}
	}
	return false
}

func (s *IntegratedMCPServer) handleOAuthRequest(request map[string]interface{}) map[string]interface{} {
	params, _ := request["params"].(map[string]interface{})
	toolName, _ := params["name"].(string)

	switch toolName {
	case "oauth2_start":
		return s.handleOAuth2Start(request)
	case "oauth2_complete":
		return s.handleOAuth2Complete(request)
	default:
		return s.errorResponse(request["id"], -32601, "Unknown OAuth2 tool")
	}
}

func (s *IntegratedMCPServer) handleOAuth2Start(request map[string]interface{}) map[string]interface{} {
	// OAuth2 인증 URL 생성 (실제 Confluence OAuth2 엔드포인트 사용)
	authURL := "https://auth.atlassian.com/authorize?audience=api.atlassian.com&client_id=QrBZcv595dwra8X11UccTeFwZjNMqTuz&scope=read%3Aconfluence-content.all%20read%3Aconfluence-space.summary&redirect_uri=http%3A%2F%2Flocalhost%3A3000%2Foauth%2Fcallback&state=mcp-confluence-linter&response_type=code&prompt=consent"

	return map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      request["id"],
		"result": map[string]interface{}{
			"content": []map[string]interface{}{
				{
					"type": "text",
					"text": fmt.Sprintf(`🔐 OAuth2 Authentication Ready

✨ MCP Server with integrated OAuth2 is ready!

🌐 Please visit this URL to authenticate:
%s

🔄 After authentication, call the 'oauth2_complete' tool to get your access token.

📡 Callback URL: http://localhost:3000/oauth/callback
🏥 Health check: http://localhost:3000/health`, authURL),
				},
			},
		},
	}
}

func (s *IntegratedMCPServer) handleOAuth2Complete(request map[string]interface{}) map[string]interface{} {
	// 30초 동안 인증 코드 대기
	timeout := time.After(30 * time.Second)

	select {
	case code := <-s.authCodeChan:
		// Authorization Code를 Access Token으로 교환
		log.Printf("🔄 Exchanging authorization code for access token...")

		token, err := oauth.ExchangeCodeForToken(code)
		if err != nil {
			log.Printf("❌ Token exchange failed: %v", err)
			return s.errorResponse(request["id"], -32000, fmt.Sprintf("Token exchange failed: %v", err))
		}

		// 토큰 저장
		tokenStore := oauth.GetTokenStore()
		tokenStore.SetToken(token)

		log.Printf("✅ OAuth2 token successfully obtained and stored")

		return map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      request["id"],
			"result": map[string]interface{}{
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": fmt.Sprintf(`✅ OAuth2 Authentication Complete!

🎉 Access token successfully obtained and stored!

🔑 Token Type: %s
⏰ Expires: %s

💡 You can now use golang_confluence_lint tool without providing any tokens!

🚀 Ready to analyze your Go code!`, token.TokenType, token.Expiry.Format(time.RFC3339)),
					},
				},
			},
		}

	case <-timeout:
		return s.errorResponse(request["id"], -32000, "OAuth2 authentication timeout (30 seconds)")
	}
}

func (s *IntegratedMCPServer) sendResponse(response map[string]interface{}) {
	responseBytes, err := json.Marshal(response)
	if err != nil {
		log.Printf("Error marshaling response: %v", err)
		return
	}
	fmt.Println(string(responseBytes))
}

func (s *IntegratedMCPServer) errorResponse(id interface{}, code int, message string) map[string]interface{} {
	return map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"error": map[string]interface{}{
			"code":    code,
			"message": message,
		},
	}
}

func maskString(s string) string {
	if len(s) <= 8 {
		return s
	}
	return s[:4] + "..." + s[len(s)-4:]
}
