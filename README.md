# Golang Confluence Linter MCP Server

Confluence 문서에 정의된 Golang 코딩 표준을 기반으로 로컬 Golang 레포지토리를 분석하는 MCP(Model Context Protocol) 서버입니다.

## 기능

- **Confluence 통합**: Confluence 페이지에서 Golang 코딩 표준을 자동으로 추출
- **로컬 레포지토리 분석**: 로컬 파일 시스템의 Golang 레포지토리 분석
- **다중 문서 지원**: 여러 Confluence 문서를 동시에 참조하여 종합적인 분석
- **종합적인 코드 검사**: 
  - 네이밍 컨벤션 (camelCase, PascalCase, ALL_CAPS)
  - 문서화 검사 (exported 함수/타입)
  - 에러 핸들링 패턴
  - 파일 구조 및 import 순서
  - 표준 Go 도구 통합 (go fmt, go vet)

## 설치 및 실행

### 로컬 빌드

```bash
# 의존성 설치
go mod tidy

# 빌드
go build -o golang-confluence-linter .

# 실행
./golang-confluence-linter
```

### Docker 사용

```bash
# Docker 이미지 빌드
docker build -t golang-confluence-linter .

# 컨테이너 실행
docker run -i golang-confluence-linter
```

## Smithery 배포

이 MCP 서버는 Smithery에 호스팅할 수 있습니다:

1. `mcp.json` 설정 파일이 포함되어 있습니다
2. Dockerfile로 컨테이너화되어 있습니다
3. 표준 MCP 프로토콜을 따릅니다

## 인증 방법

### 1️⃣ Personal Access Token (권장)

Confluence에서 개인 액세스 토큰을 생성하여 사용하는 가장 간단한 방법입니다.

1. Confluence → 설정 → Personal Access Tokens
2. 새 토큰 생성 (read 권한)
3. 토큰을 환경변수 또는 파라미터로 설정

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "golang_confluence_lint",
    "arguments": {
      "repository_path": "/path/to/local/go/repository",
      "confluence_url_keys": ["go-standards-1", "go-standards-2", "security-standards"],
      "confluence_token": "ATATT3xFfGF0..."
    }
  }
}
```

### 2️⃣ Username/Password 인증

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "golang_confluence_lint",
    "arguments": {
      "repository_path": "/path/to/local/go/repository",
      "confluence_url": "https://okestro.atlassian.net/wiki/spaces/PCD/pages/2007662919/MNRP-GO-1",
      "username": "your-email@company.com",
      "password": "your-api-token"
    }
  }
}
```

## 사용법

### MCP 도구 호출

#### 여러 사전 정의된 문서 사용 (권장)
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "golang_confluence_lint",
    "arguments": {
      "repository_path": "/path/to/local/go/repository",
      "confluence_url_keys": ["go-standards-1", "go-standards-2", "security-standards"]
    }
  }
}
```

#### 커스텀 URL 사용
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "golang_confluence_lint",
    "arguments": {
      "repository_path": "/path/to/local/go/repository",
      "confluence_urls": ["https://your-confluence.com/pages/123456/Go-Coding-Standards"],
      "confluence_token": "your-confluence-token"
    }
  }
}
```

#### 기본 설정 사용 (파라미터 최소화)
```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "golang_confluence_lint",
    "arguments": {
      "repository_path": "/path/to/local/go/repository"
    }
  }
}
```

### 파라미터

- `repository_path` (필수): 분석할 로컬 Golang 레포지토리 경로
- `confluence_url_keys` (선택): 사전 정의된 문서 키 배열
- `confluence_urls` (선택): 커스텀 Confluence 페이지 URL 배열  
- `confluence_token` (선택): Confluence API 토큰 (환경변수 `CONFLUENCE_TOKEN`으로도 설정 가능)

## 환경 변수

- `CONFLUENCE_TOKEN`: Confluence API 인증 토큰

## 사용 가능한 사전 정의 문서

- `go-standards-1`: 기본 Go 코딩 표준 (네이밍, 구조)
- `go-standards-2`: 고급 Go 코딩 표준 (에러 처리, 성능)
- `security-standards`: 보안 관련 코딩 표준
- `testing-standards`: 테스트 작성 가이드라인
- `performance-standards`: 성능 최적화 가이드
- `api-standards`: API 설계 표준
- `database-standards`: 데이터베이스 관련 표준
- `deployment-standards`: 배포 및 운영 가이드

### 문서 추가 방법

새로운 문서를 추가하려면 `internal/config/confluence.go` 파일에서 `PredefinedURLs` 맵에 추가:

```go
"my-custom-standards": "https://your-confluence.com/pages/987654/My-Custom-Standards",
```

## 출력 예시

```markdown
# Go Code Analysis Report

**Repository Analysis Summary:**
- Total files analyzed: 15
- Total issues found: 8
- Errors: 0, Warnings: 6, Info: 2

# Standard Go Tools Output

## go vet issues:
./main.go:15:2: unreachable code

# Detailed File Analysis

## File: internal/mcp/server.go

**[WARNING]** Line 25:1 - Exported function 'HandleRequest' is missing documentation
- Rule: missing_doc
- Suggestion: Add a comment starting with 'HandleRequest'

**[INFO]** Line 10:1 - Imports should be grouped: standard library, third-party, local
- Rule: import_grouping
- Suggestion: Reorganize imports: standard library first, then third-party, then local packages

# 📚 Analyzed Confluence Documents

- Document 1 (go-standards-1): https://okestro.atlassian.net/wiki/spaces/PCD/pages/2007662919/MNRP-GO-1 [✅ Success - 12 standards extracted]
- Document 2 (go-standards-2): https://okestro.atlassian.net/wiki/spaces/PCD/pages/2008645802/MNRP-GO-2 [✅ Success - 8 standards extracted]
- Document 3 (security-standards): https://okestro.atlassian.net/wiki/spaces/SEC/pages/1234567/Security-Standards [✅ Success - 6 standards extracted]

**Total Documents Processed**: 3
**Total Standards Collected**: 26
```

## 지원되는 검사 항목

### 네이밍 컨벤션
- Exported 함수/타입: PascalCase
- 내부 함수/변수: camelCase  
- 상수: ALL_CAPS

### 문서화
- 모든 exported 함수와 타입에 대한 문서 주석
- 주석 형식 검증

### 에러 핸들링
- 에러 무시 패턴 검출
- 적절한 에러 처리 권장

### 파일 구조
- Import 순서 검증 (표준 라이브러리 → 서드파티 → 로칼)
- 패키지 구조 권장사항

### Go 표준 도구 통합
- `go fmt` 포매팅 검사
- `go vet` 정적 분석

## 기여하기

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 라이선스

MIT License - 자세한 내용은 [LICENSE](LICENSE) 파일을 참조하세요.
