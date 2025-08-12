.PHONY: build clean test run docker-build docker-run lint fmt

# 변수 설정
BINARY_NAME=golang-confluence-linter
DOCKER_IMAGE=golang-confluence-linter
VERSION=1.0.0

# 기본 타겟
all: clean build

# MCP 서버 빌드 (통합 OAuth2 포함)
build:
	go build -o $(BINARY_NAME) .

# 정리
clean:
	go clean
	rm -f $(BINARY_NAME)

# 테스트 실행
test:
	go test ./...

# 로컬 실행
run: build
	./$(BINARY_NAME)

# Docker 이미지 빌드
docker-build:
	docker build -t $(DOCKER_IMAGE):$(VERSION) .
	docker tag $(DOCKER_IMAGE):$(VERSION) $(DOCKER_IMAGE):latest

# Docker 컨테이너 실행
docker-run: docker-build
	docker run -i $(DOCKER_IMAGE):latest

# 코드 린트
lint:
	go vet ./...
	golangci-lint run

# 코드 포맷팅
fmt:
	go fmt ./...

# 의존성 정리
tidy:
	go mod tidy

# 개발 환경 설정
dev-setup:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# 크로스 컴파일 (Linux, Windows, macOS)
build-all:
	GOOS=linux GOARCH=amd64 go build -o dist/$(BINARY_NAME)-linux-amd64 .
	GOOS=windows GOARCH=amd64 go build -o dist/$(BINARY_NAME)-windows-amd64.exe .
	GOOS=darwin GOARCH=amd64 go build -o dist/$(BINARY_NAME)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -o dist/$(BINARY_NAME)-darwin-arm64 .

# 릴리스 준비
release: clean build-all
	@echo "Release $(VERSION) built successfully"