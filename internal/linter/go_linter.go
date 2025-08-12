package linter

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"golang-confluence-linter/internal/confluence"
	"golang-confluence-linter/internal/git"
)

type GoLinter struct {
	gitHandler *git.Handler
	fileSet    *token.FileSet
}

type LintResult struct {
	File    string  `json:"file"`
	Issues  []Issue `json:"issues"`
	Summary Summary `json:"summary"`
}

type Issue struct {
	Line       int    `json:"line"`
	Column     int    `json:"column"`
	Type       string `json:"type"`
	Severity   string `json:"severity"`
	Message    string `json:"message"`
	Rule       string `json:"rule"`
	Suggestion string `json:"suggestion,omitempty"`
}

type Summary struct {
	TotalFiles   int `json:"total_files"`
	TotalIssues  int `json:"total_issues"`
	ErrorCount   int `json:"error_count"`
	WarningCount int `json:"warning_count"`
	InfoCount    int `json:"info_count"`
}

func NewGoLinter() *GoLinter {
	return &GoLinter{
		gitHandler: git.NewHandler(),
		fileSet:    token.NewFileSet(),
	}
}

func (l *GoLinter) AnalyzeRepository(repoPath string, standards *confluence.CodingStandards) (string, error) {
	// Go 파일들 찾기
	goFiles, err := l.gitHandler.FindGoFiles(repoPath)
	if err != nil {
		return "", fmt.Errorf("failed to find Go files: %w", err)
	}

	if len(goFiles) == 0 {
		return "No Go files found in the repository.", nil
	}

	var allResults []LintResult
	summary := Summary{TotalFiles: len(goFiles)}

	// 각 Go 파일 분석
	for _, filePath := range goFiles {
		relPath, err := l.gitHandler.GetRelativePath(repoPath, filePath)
		if err != nil {
			continue
		}

		result, err := l.analyzeFile(filePath, relPath, standards)
		if err != nil {
			continue // 파일 분석 실패시 다음 파일로 진행
		}

		allResults = append(allResults, result)
		summary.TotalIssues += len(result.Issues)

		for _, issue := range result.Issues {
			switch issue.Severity {
			case "error":
				summary.ErrorCount++
			case "warning":
				summary.WarningCount++
			case "info":
				summary.InfoCount++
			}
		}
	}

	// 추가적인 Go 도구들 실행
	toolResults, err := l.runGoTools(repoPath)
	if err != nil {
		// 도구 실행 실패는 경고만 출력하고 계속 진행
		fmt.Printf("Warning: Failed to run Go tools: %v\n", err)
	}

	// 결과 포맷팅
	return l.formatResults(allResults, summary, toolResults), nil
}

func (l *GoLinter) analyzeFile(filePath, relPath string, standards *confluence.CodingStandards) (LintResult, error) {
	result := LintResult{
		File:   relPath,
		Issues: []Issue{},
	}

	// 파일 내용 읽기
	content, err := os.ReadFile(filePath)
	if err != nil {
		return result, fmt.Errorf("failed to read file: %w", err)
	}

	// AST 파싱
	astFile, err := parser.ParseFile(l.fileSet, filePath, content, parser.ParseComments)
	if err != nil {
		result.Issues = append(result.Issues, Issue{
			Line:     1,
			Column:   1,
			Type:     "syntax",
			Severity: "error",
			Message:  fmt.Sprintf("Failed to parse file: %v", err),
			Rule:     "syntax_error",
		})
		return result, nil
	}

	// 다양한 검사 수행
	l.checkNamingConventions(astFile, standards.NamingConventions, &result)
	l.checkDocumentation(astFile, standards.Documentation, &result)
	l.checkErrorHandling(astFile, standards.ErrorHandling, &result)
	l.checkFileStructure(astFile, standards.FileStructure, &result)

	return result, nil
}

func (l *GoLinter) checkNamingConventions(astFile *ast.File, rules []string, result *LintResult) {
	ast.Inspect(astFile, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			if node.Name != nil {
				l.checkFunctionNaming(node, rules, result)
			}
		case *ast.TypeSpec:
			l.checkTypeNaming(node, rules, result)
		case *ast.ValueSpec:
			l.checkVariableNaming(node, rules, result)
		}
		return true
	})
}

func (l *GoLinter) checkFunctionNaming(funcDecl *ast.FuncDecl, rules []string, result *LintResult) {
	name := funcDecl.Name.Name
	pos := l.fileSet.Position(funcDecl.Pos())

	// exported 함수는 대문자로 시작해야 함
	if ast.IsExported(name) {
		if !regexp.MustCompile("^[A-Z][a-zA-Z0-9]*$").MatchString(name) {
			result.Issues = append(result.Issues, Issue{
				Line:       pos.Line,
				Column:     pos.Column,
				Type:       "naming",
				Severity:   "warning",
				Message:    fmt.Sprintf("Exported function '%s' should follow PascalCase convention", name),
				Rule:       "exported_naming",
				Suggestion: "Use PascalCase for exported functions",
			})
		}
	} else {
		// unexported 함수는 소문자로 시작하는 camelCase
		if !regexp.MustCompile("^[a-z][a-zA-Z0-9]*$").MatchString(name) {
			result.Issues = append(result.Issues, Issue{
				Line:       pos.Line,
				Column:     pos.Column,
				Type:       "naming",
				Severity:   "warning",
				Message:    fmt.Sprintf("Function '%s' should follow camelCase convention", name),
				Rule:       "function_naming",
				Suggestion: "Use camelCase for function names",
			})
		}
	}
}

func (l *GoLinter) checkTypeNaming(typeSpec *ast.TypeSpec, rules []string, result *LintResult) {
	name := typeSpec.Name.Name
	pos := l.fileSet.Position(typeSpec.Pos())

	if ast.IsExported(name) {
		if !regexp.MustCompile("^[A-Z][a-zA-Z0-9]*$").MatchString(name) {
			result.Issues = append(result.Issues, Issue{
				Line:       pos.Line,
				Column:     pos.Column,
				Type:       "naming",
				Severity:   "warning",
				Message:    fmt.Sprintf("Exported type '%s' should follow PascalCase convention", name),
				Rule:       "type_naming",
				Suggestion: "Use PascalCase for exported types",
			})
		}
	}
}

func (l *GoLinter) checkVariableNaming(valueSpec *ast.ValueSpec, rules []string, result *LintResult) {
	for _, name := range valueSpec.Names {
		if name.Name == "_" {
			continue // 빈 식별자는 무시
		}

		pos := l.fileSet.Position(name.Pos())

		// 상수인지 확인
		if valueSpec.Type == nil && len(valueSpec.Values) > 0 {
			// 상수라면 ALL_CAPS 권장
			if ast.IsExported(name.Name) {
				if !regexp.MustCompile("^[A-Z][A-Z0-9_]*$").MatchString(name.Name) {
					result.Issues = append(result.Issues, Issue{
						Line:       pos.Line,
						Column:     pos.Column,
						Type:       "naming",
						Severity:   "info",
						Message:    fmt.Sprintf("Constant '%s' should use ALL_CAPS convention", name.Name),
						Rule:       "constant_naming",
						Suggestion: "Use ALL_CAPS for constants",
					})
				}
			}
		}
	}
}

func (l *GoLinter) checkDocumentation(astFile *ast.File, rules []string, result *LintResult) {
	ast.Inspect(astFile, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			if ast.IsExported(node.Name.Name) && node.Doc == nil {
				pos := l.fileSet.Position(node.Pos())
				result.Issues = append(result.Issues, Issue{
					Line:       pos.Line,
					Column:     pos.Column,
					Type:       "documentation",
					Severity:   "warning",
					Message:    fmt.Sprintf("Exported function '%s' is missing documentation", node.Name.Name),
					Rule:       "missing_doc",
					Suggestion: fmt.Sprintf("Add a comment starting with '%s'", node.Name.Name),
				})
			}
		case *ast.TypeSpec:
			if ast.IsExported(node.Name.Name) && node.Doc == nil {
				pos := l.fileSet.Position(node.Pos())
				result.Issues = append(result.Issues, Issue{
					Line:       pos.Line,
					Column:     pos.Column,
					Type:       "documentation",
					Severity:   "warning",
					Message:    fmt.Sprintf("Exported type '%s' is missing documentation", node.Name.Name),
					Rule:       "missing_doc",
					Suggestion: fmt.Sprintf("Add a comment starting with '%s'", node.Name.Name),
				})
			}
		}
		return true
	})
}

func (l *GoLinter) checkErrorHandling(astFile *ast.File, rules []string, result *LintResult) {
	ast.Inspect(astFile, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			// err를 무시하는 패턴 검사
			for i, lhs := range node.Lhs {
				if ident, ok := lhs.(*ast.Ident); ok && ident.Name == "_" {
					if len(node.Rhs) > i {
						if call, ok := node.Rhs[i].(*ast.CallExpr); ok {
							pos := l.fileSet.Position(call.Pos())
							result.Issues = append(result.Issues, Issue{
								Line:       pos.Line,
								Column:     pos.Column,
								Type:       "error_handling",
								Severity:   "warning",
								Message:    "Error is being ignored with blank identifier",
								Rule:       "ignored_error",
								Suggestion: "Handle errors explicitly instead of ignoring them",
							})
						}
					}
				}
			}
		}
		return true
	})
}

func (l *GoLinter) checkFileStructure(astFile *ast.File, rules []string, result *LintResult) {
	// 임포트 순서 검사
	if len(astFile.Imports) > 1 {
		var lastImportType int // 0: standard, 1: third-party, 2: local
		for _, imp := range astFile.Imports {
			importPath := strings.Trim(imp.Path.Value, "\"")
			currentType := l.getImportType(importPath)

			if currentType < lastImportType {
				pos := l.fileSet.Position(imp.Pos())
				result.Issues = append(result.Issues, Issue{
					Line:       pos.Line,
					Column:     pos.Column,
					Type:       "import_order",
					Severity:   "info",
					Message:    "Imports should be grouped: standard library, third-party, local",
					Rule:       "import_grouping",
					Suggestion: "Reorganize imports: standard library first, then third-party, then local packages",
				})
				break
			}
			lastImportType = currentType
		}
	}
}

func (l *GoLinter) getImportType(importPath string) int {
	// 표준 라이브러리 패키지들
	standardPkgs := []string{"fmt", "os", "io", "net", "http", "context", "time", "strings", "strconv", "encoding", "crypto", "database"}

	for _, pkg := range standardPkgs {
		if strings.HasPrefix(importPath, pkg) {
			return 0 // standard library
		}
	}

	if strings.Contains(importPath, ".") {
		return 1 // third-party (contains domain)
	}

	return 2 // local
}

func (l *GoLinter) runGoTools(repoPath string) (string, error) {
	var toolOutput strings.Builder

	// go fmt 체크
	if output, err := l.runCommand(repoPath, "go", "fmt", "./..."); err == nil {
		if output != "" {
			toolOutput.WriteString("## go fmt issues:\n")
			toolOutput.WriteString(output)
			toolOutput.WriteString("\n\n")
		}
	}

	// go vet 실행
	if output, err := l.runCommand(repoPath, "go", "vet", "./..."); err == nil {
		if output != "" {
			toolOutput.WriteString("## go vet issues:\n")
			toolOutput.WriteString(output)
			toolOutput.WriteString("\n\n")
		}
	}

	return toolOutput.String(), nil
}

func (l *GoLinter) runCommand(dir, command string, args ...string) (string, error) {
	cmd := exec.Command(command, args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func (l *GoLinter) formatResults(results []LintResult, summary Summary, toolResults string) string {
	var output strings.Builder

	output.WriteString("# Go Code Analysis Report\n\n")
	output.WriteString(fmt.Sprintf("**Repository Analysis Summary:**\n"))
	output.WriteString(fmt.Sprintf("- Total files analyzed: %d\n", summary.TotalFiles))
	output.WriteString(fmt.Sprintf("- Total issues found: %d\n", summary.TotalIssues))
	output.WriteString(fmt.Sprintf("- Errors: %d, Warnings: %d, Info: %d\n\n", summary.ErrorCount, summary.WarningCount, summary.InfoCount))

	if toolResults != "" {
		output.WriteString("# Standard Go Tools Output\n\n")
		output.WriteString(toolResults)
	}

	output.WriteString("# Detailed File Analysis\n\n")

	for _, result := range results {
		if len(result.Issues) == 0 {
			continue
		}

		output.WriteString(fmt.Sprintf("## File: %s\n\n", result.File))

		for _, issue := range result.Issues {
			severity := strings.ToUpper(issue.Severity)
			output.WriteString(fmt.Sprintf("**[%s]** Line %d:%d - %s\n", severity, issue.Line, issue.Column, issue.Message))
			output.WriteString(fmt.Sprintf("- Rule: %s\n", issue.Rule))
			if issue.Suggestion != "" {
				output.WriteString(fmt.Sprintf("- Suggestion: %s\n", issue.Suggestion))
			}
			output.WriteString("\n")
		}
	}

	if summary.TotalIssues == 0 {
		output.WriteString("✅ No issues found! The code follows the coding standards well.\n")
	}

	return output.String()
}
