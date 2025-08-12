package config

// ConfluenceConfig holds Confluence-related configuration
type ConfluenceConfig struct {
	URLs map[string]string `json:"urls"`
}

// PredefinedURLs contains hardcoded Confluence URLs for coding standards
// 새로운 문서를 추가하려면 여기에 key-url 쌍을 추가하세요
var PredefinedURLs = map[string]string{
	// Go 기본 코딩 표준
	"go-standards-1": "https://okestro.atlassian.net/wiki/spaces/PCD/pages/2007662919/MNRP-GO-1",
	"go-standards-2": "https://okestro.atlassian.net/wiki/spaces/PCD/pages/2008645802/MNRP-GO-2",

	// 보안 관련 표준
	"security-standards": "https://okestro.atlassian.net/wiki/spaces/SEC/pages/1234567/Security-Standards",

	// 테스팅 가이드라인
	"testing-standards": "https://okestro.atlassian.net/wiki/spaces/QA/pages/7654321/Testing-Guidelines",

	// 성능 최적화 가이드
	"performance-standards": "https://okestro.atlassian.net/wiki/spaces/PERF/pages/9876543/Performance-Guidelines",

	// API 설계 표준
	"api-standards": "https://okestro.atlassian.net/wiki/spaces/API/pages/1111111/API-Design-Standards",

	// 데이터베이스 관련 표준
	"database-standards": "https://okestro.atlassian.net/wiki/spaces/DB/pages/2222222/Database-Standards",

	// 배포 및 운영 가이드
	"deployment-standards": "https://okestro.atlassian.net/wiki/spaces/OPS/pages/3333333/Deployment-Guidelines",
}

// GetURLByKey returns the URL for a given key
func GetURLByKey(key string) (string, bool) {
	url, exists := PredefinedURLs[key]
	return url, exists
}

// GetAllURLs returns all available URLs with their keys
func GetAllURLs() map[string]string {
	return PredefinedURLs
}

// GetAvailableKeys returns all available URL keys
func GetAvailableKeys() []string {
	keys := make([]string, 0, len(PredefinedURLs))
	for key := range PredefinedURLs {
		keys = append(keys, key)
	}
	return keys
}

// GetURLsByCategory returns URLs filtered by category prefix
func GetURLsByCategory(category string) map[string]string {
	filtered := make(map[string]string)
	for key, url := range PredefinedURLs {
		if category == "" || (len(key) > len(category) && key[:len(category)] == category) {
			filtered[key] = url
		}
	}
	return filtered
}
