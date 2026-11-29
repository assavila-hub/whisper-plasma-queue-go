package exporters

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/assavila-hub/whisper-plasma-queue-go/internal/config"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/media"
)

type Segment struct {
	ID      int     `json:"id"`
	Start   float64 `json:"start"`
	End     float64 `json:"end"`
	Text    string  `json:"text"`
	Speaker string  `json:"speaker,omitempty"`
}

func ExportAll(filePath string, segments []Segment, speakers []string, totalDuration float64, cfg config.AppConfig) (map[string]string, error) {
	outDir := filepath.Dir(filePath)
	if cfg.UseCustomOutput && cfg.CustomOutputDir != "" {
		outDir = cfg.CustomOutputDir
		if cfg.SubfolderByDate {
			outDir = filepath.Join(outDir, time.Now().Format("2006-01-02"))
		}
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	base := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	saved := make(map[string]string)

	var srtBuf, vttBuf, txtBuf, mdBuf strings.Builder
	vttBuf.WriteString("WEBVTT\n\n")
	mdBuf.WriteString(fmt.Sprintf("# Transcription: %s\n\n- **File:** `%s`\n- **Duration:** %s\n- **Model:** `%s`\n\n---\n\n",
		base, filepath.Base(filePath), media.FormatTime(totalDuration), cfg.Model))

	csvRowsHeader := []string{"ID", "Start", "End", "Text"}
	if cfg.Diarize {
		csvRowsHeader = []string{"ID", "Speaker", "Start", "End", "Text"}
	}
	_ = csvRowsHeader

	cueIdx := 1
	for idx, seg := range segments {
		clean := strings.TrimSpace(seg.Text)
		if clean == "" {
			continue
		}
		speaker := ""
		if cfg.Diarize && idx < len(speakers) {
			speaker = speakers[idx]
			segments[idx].Speaker = speaker
		}
		display := clean
		if speaker != "" {
			display = fmt.Sprintf("[%s] %s", speaker, clean)
		}
		cues := []media.Cue{{Start: seg.Start, End: seg.End, Text: display}}
		if cfg.WrapSubtitles {
			cues = media.SplitSubtitleCues(display, seg.Start, seg.End, cfg.MaxCharsPerLine, 2)
		}
		for _, c := range cues {
			srtBuf.WriteString(fmt.Sprintf("%d\n%s --> %s\n%s\n\n",
				cueIdx, media.FormatSubtitleTime(c.Start, ","), media.FormatSubtitleTime(c.End, ","), c.Text))
			vttBuf.WriteString(fmt.Sprintf("%d\n%s --> %s\n%s\n\n",
				cueIdx, media.FormatSubtitleTime(c.Start, "."), media.FormatSubtitleTime(c.End, "."), c.Text))
			cueIdx++
		}
		if txtBuf.Len() > 0 {
			txtBuf.WriteString("\n\n")
		}
		txtBuf.WriteString(display)
		if speaker != "" {
			mdBuf.WriteString(fmt.Sprintf("**[%s] %s:** %s\n\n", media.FormatTime(seg.Start), speaker, clean))
		} else {
			mdBuf.WriteString(fmt.Sprintf("**[%s]** %s\n\n", media.FormatTime(seg.Start), clean))
		}
	}

	writeText := func(ext, content string) error {
		p := filepath.Join(outDir, base+"."+ext)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return err
		}
		saved[ext] = p
		return nil
	}

	if cfg.ExportSRT {
		if err := writeText("srt", srtBuf.String()); err != nil {
			return saved, err
		}
	}
	if cfg.ExportVTT {
		if err := writeText("vtt", vttBuf.String()); err != nil {
			return saved, err
		}
	}
	if cfg.ExportTXT {
		if err := writeText("txt", txtBuf.String()+"\n"); err != nil {
			return saved, err
		}
	}
	if cfg.ExportMD {
		if err := writeText("md", mdBuf.String()); err != nil {
			return saved, err
		}
	}
	if cfg.ExportCSV {
		p := filepath.Join(outDir, base+".csv")
		f, err := os.Create(p)
		if err != nil {
			return saved, err
		}
		w := csv.NewWriter(f)
		_ = w.Write(csvRowsHeader)
		for _, seg := range segments {
			row := []string{
				fmt.Sprintf("%d", seg.ID),
				media.FormatTime(seg.Start),
				media.FormatTime(seg.End),
				strings.TrimSpace(seg.Text),
			}
			if cfg.Diarize {
				row = []string{
					fmt.Sprintf("%d", seg.ID),
					seg.Speaker,
					media.FormatTime(seg.Start),
					media.FormatTime(seg.End),
					strings.TrimSpace(seg.Text),
				}
			}
			_ = w.Write(row)
		}
		w.Flush()
		_ = f.Close()
		saved["csv"] = p
	}
	if cfg.ExportJSON {
		p := filepath.Join(outDir, base+".json")
		payload, _ := json.MarshalIndent(map[string]any{
			"file":     filePath,
			"duration": totalDuration,
			"segments": segments,
		}, "", "  ")
		if err := os.WriteFile(p, payload, 0o644); err != nil {
			return saved, err
		}
		saved["json"] = p
	}

	return saved, nil
}
