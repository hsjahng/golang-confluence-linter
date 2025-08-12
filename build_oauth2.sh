#!/bin/bash

# OAuth2 완전 구현 테스트 스크립트

echo "🔧 Building OAuth2-enabled MCP Server..."
cd /Users/okestro/go/src/golang-confluence-linter
go mod tidy
go build -o golang-confluence-linter .

if [ $? -ne 0 ]; then
    echo "❌ Build failed!"
    exit 1
fi

echo "✅ Build successful!"
echo

echo "📋 OAuth2 Complete Implementation Ready!"
echo "========================================"
echo
echo "🎯 How to use OAuth2 authentication:"
echo
echo "1️⃣ Start OAuth2 flow:"
echo '   claude: "oauth2_start 도구를 실행해줘"'
echo
echo "2️⃣ Visit the provided URL and authenticate"
echo
echo "3️⃣ Complete OAuth2 flow:"
echo '   claude: "oauth2_complete 도구를 실행해줘"'
echo
echo "4️⃣ Analyze without tokens:"
echo '   claude: "golang_confluence_lint 도구로 분석해줘.'
echo '   - repository_path: /path/to/repo'
echo '   - confluence_url: https://your-confluence-url'
echo '   (토큰 파라미터 없음!)"'
echo
echo "🔑 Environment Variables (optional):"
echo "   export OAUTH2_CLIENT_SECRET=your_client_secret"
echo "   export CONFLUENCE_TOKEN=fallback_token"
echo
echo "🚀 Ready to use OAuth2-powered MCP server!"
