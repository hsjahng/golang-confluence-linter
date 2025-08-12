#!/bin/bash

# Confluence URL 하드코딩 구현 테스트 스크립트

echo "🔧 Building Confluence URL Hardcoded MCP Server..."
cd /Users/okestro/go/src/golang-confluence-linter
go mod tidy
go build -o golang-confluence-linter .

if [ $? -ne 0 ]; then
    echo "❌ Build failed!"
    exit 1
fi

echo "✅ Build successful!"
echo

echo "📋 Hardcoded Confluence URLs Implementation Ready!"
echo "================================================="
echo
echo "🎯 Available tools:"
echo
echo "1️⃣ List available URLs:"
echo '   claude: "list_confluence_urls 도구를 실행해줘"'
echo
echo "2️⃣ Analyze with predefined URL key:"
echo '   claude: "golang_confluence_lint 도구로 분석해줘.'
echo '   - repository_path: /path/to/repo'
echo '   - confluence_url_key: go-standards"'
echo
echo "3️⃣ Analyze with custom URL (fallback):"
echo '   claude: "golang_confluence_lint 도구로 분석해줘.'
echo '   - repository_path: /path/to/repo'
echo '   - confluence_url: https://custom-confluence-url"'
echo
echo "4️⃣ Default behavior (no URL specified):"
echo '   claude: "golang_confluence_lint 도구로 분석해줘.'
echo '   - repository_path: /path/to/repo'
echo '   (자동으로 go-standards 사용)"'
echo
echo "🔗 Available URL keys:"
echo "   - go-standards"
echo "   - python-standards"  
echo "   - java-standards"
echo "   - javascript-standards"
echo "   - general-standards"
echo
echo "🚀 Ready to use predefined Confluence URLs!"
