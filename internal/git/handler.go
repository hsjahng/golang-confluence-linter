package git

import (
	"fmt"
	"os"
	"path/filepath"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) ValidateRepository(repositoryPath string) (string, func(), error) {
	// 절대 경로로 변환
	absPath, err := filepath.Abs(repositoryPath)
	if err != nil {
		return "", nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	// 디렉토리 존재 여부 확인
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return "", nil, fmt.Errorf("repository path does not exist: %s", absPath)
	}

	// 디렉토리인지 확인
	fileInfo, err := os.Stat(absPath)
	if err != nil {
		return "", nil, fmt.Errorf("failed to stat repository path: %w", err)
	}

	if !fileInfo.IsDir() {
		return "", nil, fmt.Errorf("repository path is not a directory: %s", absPath)
	}

	// Git 레포지토리인지 확인 (선택사항)
	gitPath := filepath.Join(absPath, ".git")
	if _, err := os.Stat(gitPath); err == nil {
		// Git 레포지토리임을 확인
	}

	// cleanup 함수는 로컬 파일이므로 아무 작업도 하지 않음
	cleanup := func() {
		// 로컬 레포지토리이므로 정리할 것이 없음
	}

	return absPath, cleanup, nil
}

func (h *Handler) FindGoFiles(repoPath string) ([]string, error) {
	var goFiles []string

	err := filepath.Walk(repoPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// .git 디렉토리와 vendor 디렉토리 제외
		if info.IsDir() {
			if info.Name() == ".git" || info.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}

		// .go 파일만 포함 (테스트 파일 포함)
		if filepath.Ext(path) == ".go" {
			goFiles = append(goFiles, path)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk repository: %w", err)
	}

	return goFiles, nil
}

func (h *Handler) GetRelativePath(repoPath, filePath string) (string, error) {
	relPath, err := filepath.Rel(repoPath, filePath)
	if err != nil {
		return "", fmt.Errorf("failed to get relative path: %w", err)
	}
	return relPath, nil
}
