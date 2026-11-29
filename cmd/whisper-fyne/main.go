package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/assavila-hub/whisper-plasma-queue-go/internal/config"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/ipc"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/media"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/ollama"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/queue"
)

func main() {
	backendURL := flag.String("backend", "", "Optional HTTP backend URL (e.g. Python QueueEngine)")
	titleOverride := flag.String("title", "", "Optional window title override")
	flag.Parse()
	initialArgs := flag.Args()

	if *backendURL == "" && ipc.SendToRunningInstance(initialArgs) {
		return
	}

	appID := "com.assavila.whisperqueue.go"
	if *backendURL != "" {
		appID = "com.assavila.whisperqueue.pi"
	}
	a := app.NewWithID(appID)
	sharedTheme := newSharedTheme()
	a.Settings().SetTheme(sharedTheme)

	var eng Backend
	if *backendURL != "" {
		eng = newHTTPBackend(*backendURL)
	} else {
		eng = &localBackend{eng: queue.NewEngine(nil)}
	}
	if len(initialArgs) > 0 {
		eng.AddPaths(initialArgs)
	}
	defer eng.Stop()

	cfg := eng.Snapshot().Config
	lang := cfg.AppLanguage
	if lang == "" {
		lang = "en_US"
	}

	winTitle := tr(lang, "app_title")
	if *titleOverride != "" {
		winTitle = *titleOverride
	}
	w := a.NewWindow(winTitle)
	w.Resize(fyne.NewSize(float32(sharedTheme.design.WindowWidth), float32(sharedTheme.design.WindowHeight)))

	if *backendURL == "" {
		if ln := ipc.StartServer(func(paths []string) {
			if len(paths) > 0 {
				eng.AddPaths(paths)
			}
			fyne.Do(func() {
				w.Show()
				w.RequestFocus()
			})
		}); ln != nil {
			defer ln.Close()
		}
	}

	w.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		paths := make([]string, 0, len(uris))
		for _, u := range uris {
			paths = append(paths, u.Path())
		}
		eng.AddPaths(paths)
	})

	saveCfg := func(fn func(*config.AppConfig)) {
		c := eng.Snapshot().Config
		fn(&c)
		eng.UpdateConfig(c)
	}

	// 1. TOP TOOLBAR
	btnAddFiles := widget.NewButton(tr(lang, "btn_add_files"), func() {
		dialog.ShowFileOpen(func(rc fyne.URIReadCloser, err error) {
			if err == nil && rc != nil {
				eng.AddPaths([]string{rc.URI().Path()})
				_ = rc.Close()
			}
		}, w)
	})
	btnAddFiles.Importance = widget.HighImportance

	btnAddFolder := widget.NewButton(tr(lang, "btn_add_folder"), func() {
		dialog.ShowFolderOpen(func(lu fyne.ListableURI, err error) {
			if err == nil && lu != nil {
				eng.AddPaths([]string{lu.Path()})
			}
		}, w)
	})

	btnClearDone := widget.NewButton(tr(lang, "btn_clear_done"), func() { eng.ClearCompleted() })
	btnPause := widget.NewButton(tr(lang, "btn_pause"), nil)
	btnPause.OnTapped = func() {
		paused := eng.TogglePause()
		if paused {
			btnPause.SetText(tr(lang, "btn_resume"))
			btnPause.Importance = widget.WarningImportance
		} else {
			btnPause.SetText(tr(lang, "btn_pause"))
			btnPause.Importance = widget.MediumImportance
		}
		btnPause.Refresh()
	}

	btnHistory := widget.NewButton(tr(lang, "btn_history"), func() {
		openHistoryDialog(w, eng.Snapshot().Config)
	})

	lblUILang := widget.NewLabel(tr(lang, "lbl_app_lang"))
	filterEntry := widget.NewEntry()
	filterEntry.SetPlaceHolder(tr(lang, "filter_ph"))

	// 2. BATCH SUMMARY BAR
	lblBatchStatus := canvas.NewText(fmt.Sprintf(tr(lang, "batch_status"), 0, 0, 0, 0), colBlue)
	lblBatchStatus.TextStyle = fyne.TextStyle{Bold: true}
	lblBatchTime := canvas.NewText(fmt.Sprintf(tr(lang, "batch_time"), "--:--", "--:--"), colSubtext)
	summaryCard := canvas.NewRectangle(colMantle)
	summaryCard.CornerRadius = 8
	summaryCard.StrokeColor = colSurface0
	summaryCard.StrokeWidth = 1
	summaryBar := container.NewStack(
		summaryCard,
		container.NewPadded(container.NewHBox(lblBatchStatus, layout.NewSpacer(), lblBatchTime)),
	)

	// 3. OPTIONS & AI PANEL (4 ROWS MATCHING WHISPER AI - PI)
	lblModel := widget.NewLabel(tr(lang, "lbl_model"))
	selModel := widget.NewSelect([]string{"large-v3-turbo", "large-v3", "medium", "small", "base", "tiny"}, func(v string) {
		saveCfg(func(c *config.AppConfig) { c.Model = v })
	})
	selModel.SetSelected(cfg.Model)

	lblPrec := widget.NewLabel(tr(lang, "lbl_precision"))
	selPrec := widget.NewSelect([]string{tr(lang, "prec_fast"), tr(lang, "prec_accurate")}, func(v string) {
		saveCfg(func(c *config.AppConfig) {
			if strings.Contains(v, "5") {
				c.PrecisionMode = "accurate"
			} else {
				c.PrecisionMode = "fast"
			}
		})
	})
	if cfg.PrecisionMode == "accurate" {
		selPrec.SetSelectedIndex(1)
	} else {
		selPrec.SetSelectedIndex(0)
	}

	lblDev := widget.NewLabel(tr(lang, "lbl_device"))
	selDev := widget.NewSelect([]string{tr(lang, "device_auto"), tr(lang, "device_cuda"), tr(lang, "device_cpu")}, nil)
	selDev.SetSelectedIndex(0)

	lblAudioLang := widget.NewLabel(tr(lang, "lbl_audio_lang"))
	selAudioLang := widget.NewSelect([]string{
		"Auto Detect (auto)", "English (en)", "Portuguese (pt)",
		"Spanish (es)", "French (fr)", "German (de)", "Italian (it)", "Japanese (ja)",
	}, func(v string) {
		code := "auto"
		if i := strings.LastIndex(v, "("); i >= 0 {
			code = strings.TrimSuffix(v[i+1:], ")")
		}
		saveCfg(func(c *config.AppConfig) { c.Language = code })
	})
	selAudioLang.SetSelectedIndex(0)
	for idx, opt := range []string{
		"Auto Detect (auto)", "English (en)", "Portuguese (pt)",
		"Spanish (es)", "French (fr)", "German (de)", "Italian (it)", "Japanese (ja)",
	} {
		if strings.Contains(opt, "("+cfg.Language+")") {
			selAudioLang.SetSelectedIndex(idx)
			break
		}
	}

	lblMode := widget.NewLabel(tr(lang, "lbl_mode"))
	selMode := widget.NewSelect([]string{tr(lang, "mode_transcribe"), tr(lang, "mode_translate")}, func(v string) {
		saveCfg(func(c *config.AppConfig) {
			if v == tr(lang, "mode_translate") {
				c.Task = "translate"
			} else {
				c.Task = "transcribe"
			}
		})
	})
	if cfg.Task == "translate" {
		selMode.SetSelectedIndex(1)
	} else {
		selMode.SetSelectedIndex(0)
	}

	lblFormats := widget.NewLabel(tr(lang, "lbl_formats"))
	chkSRT := widget.NewCheck(".srt", func(b bool) { saveCfg(func(c *config.AppConfig) { c.ExportSRT = b }) })
	chkSRT.SetChecked(cfg.ExportSRT)
	chkTXT := widget.NewCheck(".txt", func(b bool) { saveCfg(func(c *config.AppConfig) { c.ExportTXT = b }) })
	chkTXT.SetChecked(cfg.ExportTXT)
	chkMD := widget.NewCheck(".md (Markdown)", func(b bool) { saveCfg(func(c *config.AppConfig) { c.ExportMD = b }) })
	chkMD.SetChecked(cfg.ExportMD)
	chkVTT := widget.NewCheck(".vtt", func(b bool) { saveCfg(func(c *config.AppConfig) { c.ExportVTT = b }) })
	chkVTT.SetChecked(cfg.ExportVTT)
	chkCSV := widget.NewCheck(".csv", func(b bool) { saveCfg(func(c *config.AppConfig) { c.ExportCSV = b }) })
	chkCSV.SetChecked(cfg.ExportCSV)
	chkJSON := widget.NewCheck(".json", func(b bool) { saveCfg(func(c *config.AppConfig) { c.ExportJSON = b }) })
	chkJSON.SetChecked(cfg.ExportJSON)

	chkWrap := widget.NewCheck(tr(lang, "chk_wrap"), func(b bool) { saveCfg(func(c *config.AppConfig) { c.WrapSubtitles = b }) })
	chkWrap.SetChecked(cfg.WrapSubtitles)

	lblMaxChars := widget.NewLabel(tr(lang, "lbl_max_chars"))
	txtMaxChars := widget.NewEntry()
	txtMaxChars.SetText(fmt.Sprintf("%d", cfg.MaxCharsPerLine))
	txtMaxChars.OnChanged = func(s string) {
		if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil && n >= 20 && n <= 80 {
			saveCfg(func(c *config.AppConfig) { c.MaxCharsPerLine = n })
		}
	}

	chkDiarize := widget.NewCheck(tr(lang, "chk_diarize"), func(b bool) { saveCfg(func(c *config.AppConfig) { c.Diarize = b }) })
	chkDiarize.SetChecked(cfg.Diarize)

	txtOutDir := widget.NewEntry()
	txtOutDir.SetText(cfg.CustomOutputDir)
	txtOutDir.OnChanged = func(s string) { saveCfg(func(c *config.AppConfig) { c.CustomOutputDir = s }) }
	chkCustomOut := widget.NewCheck(tr(lang, "chk_custom_out"), func(b bool) {
		saveCfg(func(c *config.AppConfig) { c.UseCustomOutput = b })
	})
	chkCustomOut.SetChecked(cfg.UseCustomOutput)
	btnBrowse := widget.NewButton(tr(lang, "btn_browse"), func() {
		dialog.ShowFolderOpen(func(lu fyne.ListableURI, err error) {
			if err == nil && lu != nil {
				txtOutDir.SetText(lu.Path())
			}
		}, w)
	})
	chkSubDate := widget.NewCheck(tr(lang, "chk_sub_date"), func(b bool) {
		saveCfg(func(c *config.AppConfig) { c.SubfolderByDate = b })
	})
	chkSubDate.SetChecked(cfg.SubfolderByDate)
	lblPost := widget.NewLabel(tr(lang, "lbl_post"))
	postCodes := []string{"sound", "suspend", "shutdown", "none"}
	selPost := widget.NewSelect([]string{tr(lang, "post_sound"), tr(lang, "post_suspend"), tr(lang, "post_shutdown"), tr(lang, "post_none")}, nil)
	selPost.OnChanged = func(v string) {
		for idx, opt := range selPost.Options {
			if opt == v && idx < len(postCodes) {
				code := postCodes[idx]
				saveCfg(func(c *config.AppConfig) { c.PostAction = code })
				break
			}
		}
	}
	selPost.SetSelectedIndex(0)
	for idx, code := range postCodes {
		if code == cfg.PostAction {
			selPost.SetSelectedIndex(idx)
			break
		}
	}

	presets := config.LoadPresets()
	presetNames := []string{tr(lang, "preset_none")}
	for name := range presets {
		presetNames = append(presetNames, name)
	}
	lblPreset := widget.NewLabel(tr(lang, "lbl_preset"))
	selPreset := widget.NewSelect(presetNames, func(name string) {
		p, ok := presets[name]
		if !ok {
			return
		}
		if v, ok := p["model"].(string); ok {
			selModel.SetSelected(v)
		}
		if v, ok := p["diarize"].(bool); ok {
			chkDiarize.SetChecked(v)
		}
		if v, ok := p["export_srt"].(bool); ok {
			chkSRT.SetChecked(v)
		}
		if v, ok := p["export_txt"].(bool); ok {
			chkTXT.SetChecked(v)
		}
		if v, ok := p["export_md"].(bool); ok {
			chkMD.SetChecked(v)
		}
		if v, ok := p["export_vtt"].(bool); ok {
			chkVTT.SetChecked(v)
		}
	})
	selPreset.SetSelectedIndex(0)
	refreshPresetOpts := func(selected string) {
		opts := []string{tr(lang, "preset_none")}
		for name := range presets {
			opts = append(opts, name)
		}
		selPreset.SetOptions(opts)
		if selected != "" {
			selPreset.SetSelected(selected)
		} else {
			selPreset.SetSelectedIndex(0)
		}
	}
	btnSavePreset := widget.NewButton("💾", func() {
		nameEntry := widget.NewEntry()
		nameEntry.SetPlaceHolder("Preset name...")
		dialog.ShowForm("Save Preset", "Save", "Cancel", []*widget.FormItem{
			widget.NewFormItem("Name", nameEntry),
		}, func(ok bool) {
			name := strings.TrimSpace(nameEntry.Text)
			if !ok || name == "" {
				return
			}
			c := eng.Snapshot().Config
			presets[name] = map[string]any{
				"model": c.Model, "diarize": c.Diarize,
				"export_srt": c.ExportSRT, "export_txt": c.ExportTXT,
				"export_md": c.ExportMD, "export_vtt": c.ExportVTT,
			}
			_ = config.SavePresets(presets)
			refreshPresetOpts(name)
		}, w)
	})
	btnDelPreset := widget.NewButton("🗑️", func() {
		name := selPreset.Selected
		if _, isDef := config.DefaultPresets[name]; isDef || name == "" || name == tr(lang, "preset_none") {
			return
		}
		delete(presets, name)
		_ = config.SavePresets(presets)
		refreshPresetOpts("")
	})

	lblPrompt := widget.NewLabel(tr(lang, "lbl_prompt"))
	txtPrompt := widget.NewEntry()
	txtPrompt.SetPlaceHolder(tr(lang, "prompt_ph"))
	txtPrompt.SetText(cfg.InitialPrompt)
	txtPrompt.OnChanged = func(s string) { saveCfg(func(c *config.AppConfig) { c.InitialPrompt = s }) }

	lblOllamaURL := widget.NewLabel(tr(lang, "lbl_ollama_url"))
	txtOllamaURL := widget.NewEntry()
	txtOllamaURL.SetText(cfg.OllamaURL)
	txtOllamaURL.OnChanged = func(s string) { saveCfg(func(c *config.AppConfig) { c.OllamaURL = s }) }

	lblOllamaModel := widget.NewLabel(tr(lang, "lbl_ollama_model"))
	selOllamaModel := widget.NewSelectEntry([]string{cfg.OllamaModel})
	selOllamaModel.SetText(cfg.OllamaModel)
	selOllamaModel.OnChanged = func(s string) { saveCfg(func(c *config.AppConfig) { c.OllamaModel = s }) }

	refreshOllama := func() {
		url := txtOllamaURL.Text
		go func() {
			models := ollama.ListModels(url)
			if len(models) > 0 {
				fyne.Do(func() { selOllamaModel.SetOptions(models) })
			}
		}()
	}
	btnRefreshOllama := widget.NewButton("🔄", refreshOllama)

	row1 := container.NewHBox(lblModel, selModel, lblPrec, selPrec, lblDev, selDev, lblAudioLang, selAudioLang, lblMode, selMode)
	row2 := container.NewHBox(
		lblFormats, chkSRT, chkTXT, chkMD, chkVTT, chkCSV, chkJSON,
		chkWrap, lblMaxChars, container.NewGridWrap(fyne.NewSize(48, 32), txtMaxChars), chkDiarize,
	)
	row3 := container.NewBorder(
		nil, nil, chkCustomOut,
		container.NewHBox(btnBrowse, chkSubDate, lblPost, selPost),
		txtOutDir,
	)
	row4Right := container.NewHBox(
		lblOllamaURL, container.NewGridWrap(fyne.NewSize(180, 34), txtOllamaURL),
		lblOllamaModel, container.NewGridWrap(fyne.NewSize(150, 34), selOllamaModel),
		btnRefreshOllama,
	)
	row4Left := container.NewHBox(lblPreset, container.NewGridWrap(fyne.NewSize(175, 34), selPreset), btnSavePreset, btnDelPreset, lblPrompt)
	row4 := container.NewBorder(nil, nil, row4Left, row4Right, txtPrompt)

	optionsCard := widget.NewCard("", tr(lang, "group_options"), container.NewVBox(row1, row2, row3, row4))
	btnToggleOpts := widget.NewButton(tr(lang, "btn_options"), func() {
		if optionsCard.Visible() {
			optionsCard.Hide()
		} else {
			optionsCard.Show()
		}
	})

	// 4. DROPZONE + TABLE WITH EXPLICIT HEADER BAR
	dropTitle := canvas.NewText(tr(lang, "drop_title"), colBlue)
	dropTitle.TextSize = 18
	dropTitle.TextStyle = fyne.TextStyle{Bold: true}
	dropSub := canvas.NewText(tr(lang, "drop_sub"), colSubtext)
	dropIcon := canvas.NewText("🎙️", colText)
	dropIcon.TextSize = 46
	btnDropFiles := widget.NewButton(tr(lang, "btn_add_files"), func() { btnAddFiles.OnTapped() })
	btnDropFolder := widget.NewButton(tr(lang, "btn_add_folder"), func() { btnAddFolder.OnTapped() })

	dropzone := container.NewCenter(
		container.NewVBox(
			container.NewCenter(dropIcon),
			container.NewCenter(dropTitle),
			container.NewCenter(dropSub),
			container.NewCenter(container.NewHBox(btnDropFiles, btnDropFolder)),
		),
	)

	hdrFile := widget.NewLabelWithStyle(tr(lang, "hdr_file"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	hdrSize := widget.NewLabelWithStyle(tr(lang, "hdr_size"), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	hdrDur := widget.NewLabelWithStyle(tr(lang, "hdr_dur"), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	hdrProg := widget.NewLabelWithStyle(tr(lang, "hdr_prog"), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	hdrElapsed := widget.NewLabelWithStyle(tr(lang, "hdr_elapsed"), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	hdrStatus := widget.NewLabelWithStyle(tr(lang, "hdr_status"), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	hdrActions := widget.NewLabelWithStyle(tr(lang, "hdr_actions"), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

	tableHeader := container.NewBorder(
		nil, nil, nil,
		container.NewHBox(
			container.NewGridWrap(fyne.NewSize(80, 26), hdrSize),
			container.NewGridWrap(fyne.NewSize(75, 26), hdrDur),
			container.NewGridWrap(fyne.NewSize(110, 26), hdrProg),
			container.NewGridWrap(fyne.NewSize(80, 26), hdrElapsed),
			container.NewGridWrap(fyne.NewSize(160, 26), hdrStatus),
			container.NewGridWrap(fyne.NewSize(230, 26), hdrActions),
		),
		hdrFile,
	)

	var filteredTasks []queue.Task
	selectedIDs := make(map[string]bool)
	allSelected := false

	btnSelectAll := widget.NewButton(tr(lang, "btn_select_all"), func() {
		allSelected = !allSelected
		for _, t := range filteredTasks {
			if allSelected {
				selectedIDs[t.ID] = true
			} else {
				delete(selectedIDs, t.ID)
			}
		}
	})
	btnRetrySel := widget.NewButton(tr(lang, "btn_retry_sel"), func() {
		for id, ok := range selectedIDs {
			if ok {
				eng.RetryTask(id)
			}
		}
	})
	btnDelSel := widget.NewButton(tr(lang, "btn_del_sel"), func() {
		var ids []string
		for id, ok := range selectedIDs {
			if ok {
				ids = append(ids, id)
				delete(selectedIDs, id)
			}
		}
		if len(ids) > 0 {
			eng.DeleteTasks(ids)
		}
		allSelected = false
	})
	btnDelSel.Importance = widget.DangerImportance
	bulkBar := container.NewHBox(btnSelectAll, btnRetrySel, btnDelSel, layout.NewSpacer())

	queueList := widget.NewList(
		func() int { return len(filteredTasks) },
		func() fyne.CanvasObject {
			chk := widget.NewCheck("", nil)
			lblFile := widget.NewLabel("filename.mp4")
			lblSize := widget.NewLabel("0 MB")
			lblDur := widget.NewLabel("--:--")
			pbar := widget.NewProgressBar()
			lblElapsed := widget.NewLabel("--:--")
			lblStatus := widget.NewLabel("Pending")
			bUp := widget.NewButton("▲", nil)
			bDown := widget.NewButton("▼", nil)
			bView := widget.NewButton("👁️", nil)
			bFolder := widget.NewButton("📁", nil)
			bCopy := widget.NewButton("📋", nil)
			bRetry := widget.NewButton("🔄", nil)
			bDel := widget.NewButton("🗑️", nil)
			bDel.Importance = widget.DangerImportance
			actions := container.NewHBox(bUp, bDown, bView, bFolder, bCopy, bRetry, bDel)
			return container.NewBorder(
				nil, nil, chk,
				container.NewHBox(
					container.NewGridWrap(fyne.NewSize(80, 28), lblSize),
					container.NewGridWrap(fyne.NewSize(75, 28), lblDur),
					container.NewGridWrap(fyne.NewSize(110, 26), pbar),
					container.NewGridWrap(fyne.NewSize(80, 28), lblElapsed),
					container.NewGridWrap(fyne.NewSize(160, 28), lblStatus),
					container.NewGridWrap(fyne.NewSize(230, 30), actions),
				),
				lblFile,
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id >= len(filteredTasks) {
				return
			}
			t := filteredTasks[id]
			tid := t.ID
			border := obj.(*fyne.Container)
			// border.Objects: [0]=center(lblFile), [1]=left(chk), [2]=right(HBox)
			border.Objects[0].(*widget.Label).SetText(t.Filename)
			chk := border.Objects[1].(*widget.Check)
			chk.OnChanged = nil
			chk.SetChecked(selectedIDs[tid])
			chk.OnChanged = func(b bool) {
				if b {
					selectedIDs[tid] = true
				} else {
					delete(selectedIDs, tid)
				}
			}

			right := border.Objects[2].(*fyne.Container)
			right.Objects[0].(*fyne.Container).Objects[0].(*widget.Label).SetText(t.SizeStr)
			right.Objects[1].(*fyne.Container).Objects[0].(*widget.Label).SetText(t.DurationStr)
			right.Objects[2].(*fyne.Container).Objects[0].(*widget.ProgressBar).SetValue(float64(t.Pct) / 100.0)
			right.Objects[3].(*fyne.Container).Objects[0].(*widget.Label).SetText(t.Elapsed)
			right.Objects[4].(*fyne.Container).Objects[0].(*widget.Label).SetText(t.Status)

			acts := right.Objects[5].(*fyne.Container).Objects[0].(*fyne.Container)
			acts.Objects[0].(*widget.Button).OnTapped = func() { eng.MoveTask(tid, -1) }
			acts.Objects[1].(*widget.Button).OnTapped = func() { eng.MoveTask(tid, 1) }
			acts.Objects[2].(*widget.Button).OnTapped = func() {
				openViewerDialog(w, t.Filename, t.Path, t.OutputFiles, eng.Snapshot().Config)
			}
			acts.Objects[3].(*widget.Button).OnTapped = func() {
				_ = exec.Command("xdg-open", filepath.Dir(t.Path)).Start()
			}
			acts.Objects[4].(*widget.Button).OnTapped = func() {
				if p, ok := t.OutputFiles["txt"]; ok {
					if raw, err := os.ReadFile(p); err == nil {
						w.Clipboard().SetContent(string(raw))
					}
				}
			}
			acts.Objects[5].(*widget.Button).OnTapped = func() { eng.RetryTask(tid) }
			acts.Objects[6].(*widget.Button).OnTapped = func() { eng.DeleteTask(tid) }
		},
	)

	tablePanel := container.NewBorder(tableHeader, nil, nil, nil, queueList)
	centerStack := container.NewStack(dropzone, tablePanel)
	tablePanel.Hide()
	leftMainPanel := container.NewBorder(bulkBar, nil, nil, nil, centerStack)

	// 5. RIGHT-SIDE SCROLLABLE LIVE STREAM PREVIEW & FOOTER
	lblLiveHdr := widget.NewLabelWithStyle(tr(lang, "live_hdr"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	liveText := widget.NewRichTextWithText(tr(lang, "live_ph"))
	liveText.Wrapping = fyne.TextWrapWord
	setLiveText := func(txt string) {
		liveText.Segments = []widget.RichTextSegment{
			&widget.TextSegment{
				Text:  txt,
				Style: widget.RichTextStyle{Inline: false},
			},
		}
		liveText.Refresh()
	}
	liveScroll := container.NewVScroll(liveText)
	userScrolledUp := false
	liveScroll.OnScrolled = func(pos fyne.Position) {
		maxY := liveText.MinSize().Height - liveScroll.Size().Height
		if maxY > 0 && pos.Y < maxY-24 {
			userScrolledUp = true
		} else {
			userScrolledUp = false
		}
	}
	chkAutoScroll := widget.NewCheck(tr(lang, "chk_auto_scroll"), nil)
	chkAutoScroll.SetChecked(true)
	chkAutoScroll.OnChanged = func(checked bool) {
		if checked {
			userScrolledUp = false
			liveScroll.ScrollToBottom()
		}
	}
	lastLiveText := ""
	btnClearPrev := widget.NewButton(tr(lang, "btn_clear_prev"), func() {
		lastLiveText = ""
		userScrolledUp = false
		setLiveText(tr(lang, "live_ph"))
	})
	livePanel := container.NewBorder(
		container.NewHBox(lblLiveHdr, chkAutoScroll, btnClearPrev, layout.NewSpacer()),
		nil, nil, nil, liveScroll,
	)

	mainSplit := container.NewHSplit(leftMainPanel, livePanel)
	mainSplit.SetOffset(0.70)

	lblEngine := canvas.NewText(eng.EngineLabel(), colGreen)
	lblEngine.TextStyle = fyne.TextStyle{Bold: true}
	lblHardware := canvas.NewText(media.GetSystemTelemetry(), colSubtext)
	lblTip := canvas.NewText(tr(lang, "footer_tip"), colSubtext)
	footer := container.NewHBox(lblEngine, lblHardware, layout.NewSpacer(), lblTip)

	// Apply translations dynamically across EVERY widget
	applyLang := func(newLang string) {
		lang = newLang
		w.SetTitle(tr(lang, "app_title"))
		if *titleOverride != "" {
			w.SetTitle(*titleOverride)
		}
		btnAddFiles.SetText(tr(lang, "btn_add_files"))
		btnAddFolder.SetText(tr(lang, "btn_add_folder"))
		btnClearDone.SetText(tr(lang, "btn_clear_done"))
		if eng.Snapshot().IsPaused {
			btnPause.SetText(tr(lang, "btn_resume"))
		} else {
			btnPause.SetText(tr(lang, "btn_pause"))
		}
		btnHistory.SetText(tr(lang, "btn_history"))
		btnSelectAll.SetText(tr(lang, "btn_select_all"))
		btnRetrySel.SetText(tr(lang, "btn_retry_sel"))
		btnDelSel.SetText(tr(lang, "btn_del_sel"))
		lblUILang.SetText(tr(lang, "lbl_app_lang"))
		filterEntry.SetPlaceHolder(tr(lang, "filter_ph"))
		btnToggleOpts.SetText(tr(lang, "btn_options"))

		optionsCard.SetSubTitle(tr(lang, "group_options"))
		lblModel.SetText(tr(lang, "lbl_model"))
		lblPrec.SetText(tr(lang, "lbl_precision"))
		selPrec.SetOptions([]string{tr(lang, "prec_fast"), tr(lang, "prec_accurate")})
		lblDev.SetText(tr(lang, "lbl_device"))
		selDev.SetOptions([]string{tr(lang, "device_auto"), tr(lang, "device_cuda"), tr(lang, "device_cpu")})
		lblAudioLang.SetText(tr(lang, "lbl_audio_lang"))
		lblMode.SetText(tr(lang, "lbl_mode"))
		selMode.SetOptions([]string{tr(lang, "mode_transcribe"), tr(lang, "mode_translate")})
		lblFormats.SetText(tr(lang, "lbl_formats"))
		chkWrap.SetText(tr(lang, "chk_wrap"))
		lblMaxChars.SetText(tr(lang, "lbl_max_chars"))
		chkDiarize.SetText(tr(lang, "chk_diarize"))
		chkCustomOut.SetText(tr(lang, "chk_custom_out"))
		btnBrowse.SetText(tr(lang, "btn_browse"))
		chkSubDate.SetText(tr(lang, "chk_sub_date"))
		lblPost.SetText(tr(lang, "lbl_post"))
		selPost.SetOptions([]string{tr(lang, "post_sound"), tr(lang, "post_suspend"), tr(lang, "post_shutdown"), tr(lang, "post_none")})
		lblPreset.SetText(tr(lang, "lbl_preset"))
		lblPrompt.SetText(tr(lang, "lbl_prompt"))
		txtPrompt.SetPlaceHolder(tr(lang, "prompt_ph"))
		lblOllamaURL.SetText(tr(lang, "lbl_ollama_url"))
		lblOllamaModel.SetText(tr(lang, "lbl_ollama_model"))

		dropTitle.Text = tr(lang, "drop_title")
		dropTitle.Refresh()
		dropSub.Text = tr(lang, "drop_sub")
		dropSub.Refresh()
		btnDropFiles.SetText(tr(lang, "btn_add_files"))
		btnDropFolder.SetText(tr(lang, "btn_add_folder"))

		hdrFile.SetText(tr(lang, "hdr_file"))
		hdrSize.SetText(tr(lang, "hdr_size"))
		hdrDur.SetText(tr(lang, "hdr_dur"))
		hdrProg.SetText(tr(lang, "hdr_prog"))
		hdrElapsed.SetText(tr(lang, "hdr_elapsed"))
		hdrStatus.SetText(tr(lang, "hdr_status"))
		hdrActions.SetText(tr(lang, "hdr_actions"))

		lblLiveHdr.SetText(tr(lang, "live_hdr"))
		chkAutoScroll.SetText(tr(lang, "chk_auto_scroll"))
		btnClearPrev.SetText(tr(lang, "btn_clear_prev"))
		if lastLiveText == "" {
			setLiveText(tr(lang, "live_ph"))
		}
		if *titleOverride == "" {
			w.SetTitle(tr(lang, "app_title"))
		}
		lblTip.Text = tr(lang, "footer_tip")
		lblTip.Refresh()
	}

	selUILang := widget.NewSelect([]string{"🇺🇸 English (US)", "🇧🇷 Português (Brasil)", "🇪🇸 Español"}, func(v string) {
		newL := "en_US"
		if strings.Contains(v, "Português") {
			newL = "pt_BR"
		} else if strings.Contains(v, "Español") {
			newL = "es_ES"
		}
		saveCfg(func(c *config.AppConfig) { c.AppLanguage = newL })
		applyLang(newL)
	})
	switch lang {
	case "pt_BR":
		selUILang.SetSelectedIndex(1)
	case "es_ES":
		selUILang.SetSelectedIndex(2)
	default:
		selUILang.SetSelectedIndex(0)
	}

	toolbar := container.NewHBox(
		btnAddFiles, btnAddFolder, btnClearDone, btnPause, btnHistory,
		layout.NewSpacer(),
		lblUILang, selUILang,
		container.NewGridWrap(fyne.NewSize(170, 34), filterEntry),
		btnToggleOpts,
	)

	topSection := container.NewVBox(toolbar, summaryBar, optionsCard)
	w.SetContent(container.NewBorder(topSection, footer, nil, nil, mainSplit))

	refreshOllama()

	go func() {
		hwTicker := time.NewTicker(2 * time.Second)
		defer hwTicker.Stop()
		for range hwTicker.C {
			hw := media.GetSystemTelemetry()
			fyne.Do(func() {
				lblHardware.Text = hw
				lblHardware.Refresh()
			})
		}
	}()

	go func() {
		ticker := time.NewTicker(600 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			s := eng.Snapshot()
			q := strings.ToLower(strings.TrimSpace(filterEntry.Text))
			var vis []queue.Task
			var pending, proc, done int
			var totalDur, remDur float64
			for _, t := range s.Tasks {
				totalDur += t.DurationSec
				switch t.Status {
				case "Pending":
					pending++
					remDur += t.DurationSec
				case "Processing":
					proc++
					remDur += t.DurationSec
				case "Completed":
					done++
				}
				if q == "" || strings.Contains(strings.ToLower(t.Filename), q) || strings.Contains(strings.ToLower(t.Status), q) {
					vis = append(vis, t)
				}
			}

			fyne.Do(func() {
				filteredTasks = vis
				if len(s.Tasks) == 0 {
					dropzone.Show()
					tablePanel.Hide()
				} else {
					dropzone.Hide()
					tablePanel.Show()
					queueList.Refresh()
				}
				lblBatchStatus.Text = fmt.Sprintf(tr(lang, "batch_status"), len(s.Tasks), pending, proc, done)
				lblBatchStatus.Refresh()
				lblBatchTime.Text = fmt.Sprintf(tr(lang, "batch_time"), media.FormatTime(totalDur), media.FormatTime(remDur))
				lblBatchTime.Refresh()
				if len(s.LiveLines) > 0 {
					newText := strings.Join(s.LiveLines, "\n")
					if newText != lastLiveText {
						lastLiveText = newText
						setLiveText(newText)
						if chkAutoScroll.Checked && !userScrolledUp {
							liveScroll.ScrollToBottom()
						}
					}
				}
			})
		}
	}()

	w.ShowAndRun()
}
