package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

var SupportedExtensions = map[string]bool{
	".mp4": true, ".mkv": true, ".avi": true, ".mov": true, ".webm": true,
	".flv": true, ".wmv": true, ".ts": true, ".m4v": true, ".3gp": true, ".ogv": true,
	".mp3": true, ".wav": true, ".m4a": true, ".aac": true, ".flac": true,
	".ogg": true, ".opus": true, ".wma": true, ".aiff": true, ".alac": true, ".m4b": true,
}

type AppConfig struct {
	AppLanguage      string `json:"app_language"`
	Model            string `json:"model"`
	ModelPath        string `json:"model_path"`
	WhisperBin       string `json:"whisper_bin"`
	Language         string `json:"language"`
	Task             string `json:"task"`
	PrecisionMode    string `json:"precision_mode"`
	MaxCharsPerLine  int    `json:"max_chars_per_line"`
	WrapSubtitles    bool   `json:"wrap_subtitles"`
	Diarize          bool   `json:"diarize"`
	ExportSRT        bool   `json:"export_srt"`
	ExportTXT        bool   `json:"export_txt"`
	ExportVTT        bool   `json:"export_vtt"`
	ExportMD         bool   `json:"export_md"`
	ExportCSV        bool   `json:"export_csv"`
	ExportJSON       bool   `json:"export_json"`
	UseCustomOutput  bool   `json:"use_custom_output"`
	CustomOutputDir  string `json:"custom_output_dir"`
	SubfolderByDate  bool   `json:"subfolder_by_date"`
	PostAction       string `json:"post_action"`
	OllamaURL        string `json:"ollama_url"`
	OllamaModel      string `json:"ollama_model"`
	InitialPrompt    string `json:"initial_prompt"`
}

type HistoryItem struct {
	ID          string            `json:"id"`
	Filename    string            `json:"filename"`
	Path        string            `json:"path"`
	DurationSec float64           `json:"duration_sec"`
	DurationStr string            `json:"duration_str"`
	Elapsed     string            `json:"elapsed"`
	Timestamp   string            `json:"timestamp"`
	OutputFiles map[string]string `json:"output_files"`
	Model       string            `json:"model"`
}

func ConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "whisper_queue")
}

func DefaultConfig() AppConfig {
	home, _ := os.UserHomeDir()
	return AppConfig{
		AppLanguage:     "en_US",
		Model:           "large-v3-turbo",
		ModelPath:       filepath.Join(home, ".local", "share", "whisper.cpp", "ggml-large-v3-turbo.bin"),
		WhisperBin:      "whisper-cli",
		Language:        "pt",
		Task:            "transcribe",
		PrecisionMode:   "accurate",
		MaxCharsPerLine: 42,
		WrapSubtitles:   true,
		ExportSRT:       true,
		ExportTXT:       true,
		ExportMD:        true,
		CustomOutputDir: filepath.Join(home, "Documents", "Transcriptions"),
		PostAction:      "sound",
		OllamaURL:       "http://127.0.0.1:11434",
		OllamaModel:     "llama3.2:latest",
	}
}

func LoadConfig() AppConfig {
	cfg := DefaultConfig()
	path := filepath.Join(ConfigDir(), "config_go.json")
	data, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(data, &cfg)
	}
	return cfg
}

func SaveConfig(cfg AppConfig) error {
	dir := ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "config_go.json"), data, 0o644)
}

func LoadHistory() []HistoryItem {
	path := filepath.Join(ConfigDir(), "history.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var items []HistoryItem
	if err := json.Unmarshal(data, &items); err != nil {
		return nil
	}
	return items
}

func AppendHistory(item HistoryItem) {
	dir := ConfigDir()
	_ = os.MkdirAll(dir, 0o755)
	items := LoadHistory()
	items = append([]HistoryItem{item}, items...)
	if len(items) > 200 {
		items = items[:200]
	}
	data, err := json.MarshalIndent(items, "", "  ")
	if err == nil {
		_ = os.WriteFile(filepath.Join(dir, "history.json"), data, 0o644)
	}
}

func ClearHistory() {
	_ = os.MkdirAll(ConfigDir(), 0o755)
	_ = os.WriteFile(filepath.Join(ConfigDir(), "history.json"), []byte("[]"), 0o644)
}

var DefaultPresets = map[string]map[string]any{
	"Meeting PT-BR + AI": {
		"model": "large-v3-turbo", "diarize": true,
		"export_srt": false, "export_txt": true, "export_md": true,
	},
	"YouTube Subtitles (42 chars)": {
		"model": "large-v3-turbo", "diarize": false,
		"export_srt": true, "export_vtt": true, "export_txt": false, "export_md": false,
	},
	"Fast Podcast": {
		"model": "small", "diarize": true,
		"export_srt": false, "export_txt": true, "export_md": true,
	},
}

func LoadPresets() map[string]map[string]any {
	presets := make(map[string]map[string]any, len(DefaultPresets))
	for k, v := range DefaultPresets {
		presets[k] = v
	}
	data, err := os.ReadFile(filepath.Join(ConfigDir(), "presets.json"))
	if err == nil {
		var saved map[string]map[string]any
		if json.Unmarshal(data, &saved) == nil {
			for k, v := range saved {
				presets[k] = v
			}
		}
	}
	return presets
}

func SavePresets(presets map[string]map[string]any) error {
	_ = os.MkdirAll(ConfigDir(), 0o755)
	data, err := json.MarshalIndent(presets, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(ConfigDir(), "presets.json"), data, 0o644)
}
