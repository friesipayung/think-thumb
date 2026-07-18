package installer

import "fmt"

// ModelEntry represents an available AI model.
type ModelEntry struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name"`
	SizeMB      int      `json:"size_mb"`
	Quant       string   `json:"quant"`
	MinRAMGB    int      `json:"min_ram_gb"`
	SpeedRating int      `json:"speed_rating"`
	Tags        []string `json:"tags"`
}

// DefaultModels is the list of recommended models.
var DefaultModels = []ModelEntry{
	{Name: "gemma4:e2b", DisplayName: "Gemma 4 E2B", SizeMB: 1400, Quant: "Q4_K_M", MinRAMGB: 2, SpeedRating: 5, Tags: []string{"recommended"}},
	{Name: "gemma4:2b", DisplayName: "Gemma 4 2B", SizeMB: 1700, Quant: "Q4_K_M", MinRAMGB: 4, SpeedRating: 4},
	{Name: "llama3.2:1b", DisplayName: "Llama 3.2 1B", SizeMB: 1300, Quant: "Q4_K_M", MinRAMGB: 2, SpeedRating: 5, Tags: []string{"fast"}},
	{Name: "phi-4-mini", DisplayName: "Phi-4 Mini", SizeMB: 2500, Quant: "Q4_K_M", MinRAMGB: 4, SpeedRating: 3},
	{Name: "qwen3:1.7b", DisplayName: "Qwen 3 1.7B", SizeMB: 1300, Quant: "Q4_K_M", MinRAMGB: 2, SpeedRating: 4},
}

// SpeedStars returns a star rating string.
func SpeedStars(rating int) string {
	stars := ""
	for i := 0; i < 5; i++ {
		if i < rating {
			stars += "★"
		} else {
			stars += "☆"
		}
	}
	return stars
}

// FormatSizeMB formats MB as human-readable size.
func FormatSizeMB(mb int) string {
	if mb >= 1000 {
		return fmt.Sprintf("%.1f GB", float64(mb)/1000)
	}
	return fmt.Sprintf("%d MB", mb)
}

// RecommendModel suggests a model based on available RAM.
func RecommendModel(ramGB float64) *ModelEntry {
	for i := range DefaultModels {
		if float64(DefaultModels[i].MinRAMGB) <= ramGB {
			return &DefaultModels[i]
		}
	}
	return &DefaultModels[len(DefaultModels)-1]
}
