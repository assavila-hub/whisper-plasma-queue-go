package config

import (
	"encoding/json"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type DesignColors struct {
	Base     string `json:"base"`
	Mantle   string `json:"mantle"`
	Crust    string `json:"crust"`
	Surface0 string `json:"surface0"`
	Surface1 string `json:"surface1"`
	Surface2 string `json:"surface2"`
	Text     string `json:"text"`
	Subtext  string `json:"subtext"`
	Muted    string `json:"muted"`
	Blue     string `json:"blue"`
	Lavender string `json:"lavender"`
	Green    string `json:"green"`
	Teal     string `json:"teal"`
	Red      string `json:"red"`
	Peach    string `json:"peach"`
	Yellow   string `json:"yellow"`
}

type UIDesign struct {
	ThemeName    string       `json:"theme_name"`
	WindowWidth  int          `json:"window_width"`
	WindowHeight int          `json:"window_height"`
	FontSize     int          `json:"font_size"`
	BorderRadius int          `json:"border_radius"`
	Colors       DesignColors `json:"colors"`
}

func DefaultUIDesign() UIDesign {
	return UIDesign{
		ThemeName:    "Catppuccin Mocha",
		WindowWidth:  1280,
		WindowHeight: 820,
		FontSize:     13,
		BorderRadius: 8,
		Colors: DesignColors{
			Base: "#1e1e2e", Mantle: "#181825", Crust: "#11111b",
			Surface0: "#313244", Surface1: "#45475a", Surface2: "#585b70",
			Text: "#cdd6f4", Subtext: "#a6adc8", Muted: "#6c7086",
			Blue: "#89b4fa", Lavender: "#b4befe", Green: "#a6e3a1",
			Teal: "#94e2d5", Red: "#f38ba8", Peach: "#fab387", Yellow: "#f9e2af",
		},
	}
}

func LoadUIDesign() UIDesign {
	d := DefaultUIDesign()
	sharedPath := filepath.Join(ConfigDir(), "ui_design.json")
	if raw, err := os.ReadFile(sharedPath); err == nil {
		_ = json.Unmarshal(raw, &d)
		return d
	}
	if raw, err := os.ReadFile("ui_design.json"); err == nil {
		_ = json.Unmarshal(raw, &d)
		_ = os.MkdirAll(ConfigDir(), 0o755)
		_ = os.WriteFile(sharedPath, raw, 0o644)
	}
	return d
}

func ParseHexColor(hex string, fallback color.NRGBA) color.NRGBA {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) != 6 {
		return fallback
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return fallback
	}
	return color.NRGBA{R: uint8(v >> 16), G: uint8((v >> 8) & 0xff), B: uint8(v & 0xff), A: 0xff}
}
