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
