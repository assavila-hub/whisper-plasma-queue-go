package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/assavila-hub/whisper-plasma-queue-go/internal/config"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/ollama"
)

func openViewerDialog(parent fyne.Window, filename, mediaPath string, outputFiles map[string]string, cfg config.AppConfig) {
	lang := cfg.AppLanguage
	targetPath := ""
	for _, k := range []string{"txt", "md", "srt", "vtt"} {
		if p, ok := outputFiles[k]; ok && p != "" {
			targetPath = p
			break
		}
	}

	content := ""
	if targetPath != "" {
		if raw, err := os.ReadFile(targetPath); err == nil {
			content = string(raw)
		}
	}

	editor := widget.NewMultiLineEntry()
	editor.Wrapping = fyne.TextWrapWord
	editor.SetText(content)

	summaryEntry := widget.NewMultiLineEntry()
	summaryEntry.Wrapping = fyne.TextWrapWord
	summaryEntry.SetPlaceHolder("Ollama AI Summary...")

	if targetPath != "" {
		base := strings.TrimSuffix(filepath.Base(mediaPath), filepath.Ext(mediaPath))
		sumPath := filepath.Join(filepath.Dir(targetPath), base+"_summary.md")
		if raw, err := os.ReadFile(sumPath); err == nil {
			summaryEntry.SetText(string(raw))
		}
	}

	tabs := container.NewAppTabs(
		container.NewTabItem("📝 Transcript", editor),
		container.NewTabItem("🤖 AI Summary (Ollama)", summaryEntry),
	)

	btnAI := widget.NewButton(tr(lang, "dlg_btn_ai"), func() {
		txt := strings.TrimSpace(editor.Text)
		if txt == "" {
			dialog.ShowInformation("Whisper AI - GO", "Transcript is empty.", parent)
			return
		}
		tabs.SelectIndex(1)
		summaryEntry.SetText("Connecting to Ollama...")
		go func() {
			res, err := ollama.Summarize(cfg.OllamaURL, cfg.OllamaModel, txt)
			fyne.Do(func() {
				if err != nil {
					summaryEntry.SetText("Error: " + err.Error())
				} else {
					summaryEntry.SetText(res)
					if targetPath != "" {
						base := strings.TrimSuffix(filepath.Base(mediaPath), filepath.Ext(mediaPath))
						sumPath := filepath.Join(filepath.Dir(targetPath), base+"_summary.md")
						_ = os.WriteFile(sumPath, []byte(res), 0o644)
					}
				}
			})
		}()
	})

	btnCopy := widget.NewButton(tr(lang, "dlg_btn_copy"), func() {
		parent.Clipboard().SetContent(editor.Text)
	})

	btnSave := widget.NewButton(tr(lang, "dlg_btn_save"), func() {
		if targetPath == "" {
			dialog.ShowInformation("Whisper AI - GO", "No output file available to save.", parent)
			return
		}
		if err := os.WriteFile(targetPath, []byte(editor.Text), 0o644); err != nil {
			dialog.ShowError(err, parent)
		} else {
			dialog.ShowInformation("Whisper AI - GO", "Saved to:\n"+targetPath, parent)
		}
	})

	w := fyne.CurrentApp().NewWindow(fmt.Sprintf("%s - %s", tr(lang, "dlg_viewer_title"), filename))
	w.Resize(fyne.NewSize(860, 600))
	btnClose := widget.NewButton(tr(lang, "dlg_btn_close"), func() { w.Close() })
	footer := container.NewHBox(btnAI, btnCopy, btnSave, btnClose)
	w.SetContent(container.NewBorder(nil, footer, nil, nil, tabs))
	w.Show()
}

func openHistoryDialog(parent fyne.Window, cfg config.AppConfig) {
	lang := cfg.AppLanguage
	records := config.LoadHistory()

	w := fyne.CurrentApp().NewWindow(tr(lang, "hist_title"))
	w.Resize(fyne.NewSize(880, 520))

	list := widget.NewList(
		func() int { return len(records) },
		func() fyne.CanvasObject {
			return container.NewHBox(widget.NewLabel("date"), widget.NewLabel("file"), widget.NewLabel("dur"), widget.NewLabel("model"))
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id >= len(records) {
				return
			}
			r := records[id]
			box := obj.(*fyne.Container)
			box.Objects[0].(*widget.Label).SetText(r.Timestamp)
			box.Objects[1].(*widget.Label).SetText(r.Filename)
			box.Objects[2].(*widget.Label).SetText(r.DurationStr)
			box.Objects[3].(*widget.Label).SetText(r.Model)
		},
	)
	list.OnSelected = func(id widget.ListItemID) {
		if id >= 0 && id < len(records) {
			r := records[id]
			openViewerDialog(w, r.Filename, r.Path, r.OutputFiles, cfg)
		}
	}

	btnClear := widget.NewButton("🧹 Clear History", func() {
		config.ClearHistory()
		records = nil
		list.Refresh()
	})
	btnClose := widget.NewButton(tr(lang, "dlg_btn_close"), func() { w.Close() })
	footer := container.NewHBox(btnClear, btnClose)
	w.SetContent(container.NewBorder(nil, footer, nil, nil, list))
	w.Show()
}
