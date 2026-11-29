package queue

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/assavila-hub/whisper-plasma-queue-go/internal/config"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/diarization"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/exporters"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/media"
)

type Task struct {
	ID          string            `json:"id"`
	Path        string            `json:"path"`
	Filename    string            `json:"filename"`
	SizeBytes   int64             `json:"size_bytes"`
	SizeStr     string            `json:"size_str"`
	DurationSec float64           `json:"duration_sec"`
	DurationStr string            `json:"duration_str"`
	Pct         int               `json:"pct"`
	Elapsed     string            `json:"elapsed"`
	Status      string            `json:"status"`
	OutputFiles map[string]string `json:"output_files"`
}

type Snapshot struct {
	IsPaused  bool             `json:"is_paused"`
	Config    config.AppConfig `json:"config"`
	Tasks     []Task           `json:"tasks"`
	LiveLines []string         `json:"live_lines"`
}

type Engine struct {
	mu         sync.RWMutex
	cfg        config.AppConfig
	tasks      []*Task
	liveLines  []string
	isPaused   bool
	cancelCur  context.CancelFunc
	stopCh     chan struct{}
	probeCh    chan string
	onChange   func()
}

func NewEngine(onChange func()) *Engine {
	e := &Engine{
		cfg:      config.LoadConfig(),
		stopCh:   make(chan struct{}),
		probeCh:  make(chan string, 256),
		onChange: onChange,
	}
	go e.probeLoop()
	go e.workerLoop()
	return e
}

func (e *Engine) Stop() {
	close(e.stopCh)
	e.mu.Lock()
	if e.cancelCur != nil {
		e.cancelCur()
	}
	e.mu.Unlock()
}

func (e *Engine) notify() {
	if e.onChange != nil {
		e.onChange()
	}
}

func (e *Engine) UpdateConfig(cfg config.AppConfig) {
	e.mu.Lock()
	e.cfg = cfg
	e.mu.Unlock()
	_ = config.SaveConfig(cfg)
	e.notify()
}

func (e *Engine) TogglePause() bool {
	e.mu.Lock()
	e.isPaused = !e.isPaused
	paused := e.isPaused
	e.mu.Unlock()
	e.notify()
	return paused
}

func (e *Engine) AddPaths(paths []string) int {
	added := 0
	for _, raw := range paths {
		p := strings.TrimSpace(raw)
		if p == "" {
			continue
		}
		_ = filepath.WalkDir(p, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if !config.SupportedExtensions[strings.ToLower(filepath.Ext(path))] {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			e.mu.Lock()
			dup := false
			for _, t := range e.tasks {
				if t.Path == path {
					dup = true
					break
				}
			}
			if !dup {
				id := fmt.Sprintf("%d-%d", time.Now().UnixNano(), len(e.tasks))
				e.tasks = append(e.tasks, &Task{
					ID:          id,
					Path:        path,
					Filename:    filepath.Base(path),
					SizeBytes:   info.Size(),
					SizeStr:     media.FormatSize(info.Size()),
					DurationStr: "--:--",
					Elapsed:     "--:--",
					Status:      "Pending",
					OutputFiles: make(map[string]string),
				})
				added++
				select {
				case e.probeCh <- id:
				default:
				}
			}
			e.mu.Unlock()
			return nil
		})
	}
	if added > 0 {
		e.notify()
	}
	return added
}

func (e *Engine) CancelTask(id string) {
	e.mu.Lock()
	for _, t := range e.tasks {
		if t.ID == id {
			if t.Status == "Processing" && e.cancelCur != nil {
				e.cancelCur()
			} else if t.Status == "Pending" {
				t.Status = "Canceled"
			}
			break
		}
	}
	e.mu.Unlock()
	e.notify()
}

func (e *Engine) RetryTask(id string) {
	e.mu.Lock()
	for _, t := range e.tasks {
		if t.ID == id && (t.Status == "Canceled" || strings.HasPrefix(t.Status, "Error")) {
			t.Status = "Pending"
			t.Pct = 0
			t.Elapsed = "--:--"
			break
		}
	}
	e.mu.Unlock()
	e.notify()
}

func (e *Engine) MoveTask(id string, dir int) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i, t := range e.tasks {
		if t.ID == id {
			target := i + dir
			if target >= 0 && target < len(e.tasks) {
				e.tasks[i], e.tasks[target] = e.tasks[target], e.tasks[i]
				go e.notify()
				return true
			}
			return false
		}
	}
	return false
}

func (e *Engine) ClearCompleted() {
	e.mu.Lock()
	kept := make([]*Task, 0, len(e.tasks))
	for _, t := range e.tasks {
		if t.Status != "Completed" && t.Status != "Canceled" && !strings.HasPrefix(t.Status, "Error") {
			kept = append(kept, t)
		}
	}
	e.tasks = kept
	e.mu.Unlock()
	e.notify()
}

func (e *Engine) DeleteTask(id string) {
	e.DeleteTasks([]string{id})
}

func (e *Engine) DeleteTasks(ids []string) {
	drop := make(map[string]bool, len(ids))
	for _, id := range ids {
		drop[id] = true
	}
	e.mu.Lock()
	kept := make([]*Task, 0, len(e.tasks))
	for _, t := range e.tasks {
		if drop[t.ID] {
			if t.Status == "Processing" && e.cancelCur != nil {
				e.cancelCur()
			}
			continue
		}
		kept = append(kept, t)
	}
	e.tasks = kept
	e.mu.Unlock()
	e.notify()
}

func (e *Engine) Snapshot() Snapshot {
	e.mu.RLock()
	defer e.mu.RUnlock()
	tasksCopy := make([]Task, len(e.tasks))
	for i, t := range e.tasks {
		tasksCopy[i] = *t
	}
	liveCopy := append([]string(nil), e.liveLines...)
	return Snapshot{
		IsPaused:  e.isPaused,
		Config:    e.cfg,
		Tasks:     tasksCopy,
		LiveLines: liveCopy,
	}
}

func (e *Engine) probeLoop() {
	for {
		select {
		case <-e.stopCh:
			return
		case id := <-e.probeCh:
			e.mu.RLock()
			var path string
			for _, t := range e.tasks {
				if t.ID == id {
					path = t.Path
					break
				}
			}
			e.mu.RUnlock()
			if path == "" {
				continue
			}
			sz, dur := media.ProbeMedia(path)
			e.mu.Lock()
			for _, t := range e.tasks {
				if t.ID == id {
					t.SizeBytes = sz
					t.SizeStr = media.FormatSize(sz)
					t.DurationSec = dur
					t.DurationStr = media.FormatTime(dur)
					break
				}
			}
			e.mu.Unlock()
			e.notify()
		}
	}
}

func (e *Engine) workerLoop() {
	hadWork := false
	for {
		select {
		case <-e.stopCh:
			return
		default:
		}

		e.mu.Lock()
		if e.isPaused {
			e.mu.Unlock()
			time.Sleep(350 * time.Millisecond)
			continue
		}
		var current *Task
		for _, t := range e.tasks {
			if t.Status == "Pending" {
				t.Status = "Processing"
				current = t
				break
			}
		}
		cfg := e.cfg
		e.mu.Unlock()

		if current == nil {
			if hadWork {
				hadWork = false
				runPostAction(cfg.PostAction)
			}
			time.Sleep(350 * time.Millisecond)
			continue
		}
		hadWork = true
		e.notify()

		ctx, cancel := context.WithCancel(context.Background())
		e.mu.Lock()
		e.cancelCur = cancel
		e.mu.Unlock()

		e.processTask(ctx, current, cfg)
		cancel()

		e.mu.Lock()
		e.cancelCur = nil
		e.mu.Unlock()
		e.notify()
	}
}

func (e *Engine) processTask(ctx context.Context, task *Task, cfg config.AppConfig) {
	start := time.Now()
	tmpDir, err := os.MkdirTemp("", "whisper-go-*")
	if err != nil {
		e.setTaskError(task.ID, err)
		return
	}
	defer os.RemoveAll(tmpDir)

	wavPath := filepath.Join(tmpDir, "audio.wav")
	if err := media.ExtractWav16k(ctx, task.Path, wavPath); err != nil {
		if ctx.Err() != nil {
			e.setTaskStatus(task.ID, "Canceled")
		} else {
			e.setTaskError(task.ID, fmt.Errorf("ffmpeg: %w", err))
		}
		return
	}

	outBase := filepath.Join(tmpDir, "result")
	bin := cfg.WhisperBin
	if bin == "" {
		bin = "whisper-cli"
	}
	if _, err := exec.LookPath(bin); err != nil {
		home, _ := os.UserHomeDir()
		localBin := filepath.Join(home, ".local", "bin", "whisper-cli")
		if _, err2 := os.Stat(localBin); err2 == nil {
			bin = localBin
		}
	}
	modelPath := cfg.ModelPath
	if _, err := os.Stat(modelPath); err != nil {
		home, _ := os.UserHomeDir()
		whisperDir := filepath.Join(home, ".local", "share", "whisper.cpp")
		candidate := filepath.Join(whisperDir, fmt.Sprintf("ggml-%s.bin", cfg.Model))
		if _, err2 := os.Stat(candidate); err2 == nil {
			modelPath = candidate
		} else if matches, _ := filepath.Glob(filepath.Join(whisperDir, "ggml-*.bin")); len(matches) > 0 {
			modelPath = matches[0]
		}
	}
	threads := runtime.NumCPU() - 2
	if threads < 2 {
		threads = 2
	}
	beamSize := "1"
	if cfg.PrecisionMode == "accurate" {
		beamSize = "5"
	}
	args := []string{
		"-m", modelPath, "-f", wavPath, "-oj", "-of", outBase,
		"-pp", "-t", strconv.Itoa(threads), "-bs", beamSize, "-bo", beamSize,
		"-mc", "0", "-sns", "-nth", "0.6", "-et", "2.4", "-lpt", "-1.0",
	}
	vadPath := ""
	for _, dir := range []string{filepath.Dir(modelPath), filepath.Join(filepath.Dir(modelPath), "repo", "models")} {
		if vadMatches, _ := filepath.Glob(filepath.Join(dir, "*silero*.bin")); len(vadMatches) > 0 {
			vadPath = vadMatches[0]
			break
		}
	}
	if vadPath != "" {
		args = append(args, "--vad", "-vm", vadPath, "-vt", "0.5", "-vspd", "250", "-vsd", "500")
	}
	if cfg.Language != "" && cfg.Language != "auto" {
		args = append(args, "-l", cfg.Language)
	}
	if cfg.Task == "translate" {
		args = append(args, "-tr")
	}
	if cfg.InitialPrompt != "" {
		args = append(args, "--prompt", cfg.InitialPrompt)
	}

	var cmd *exec.Cmd
	if _, err := exec.LookPath("nice"); err == nil {
		cmd = exec.CommandContext(ctx, "nice", append([]string{"-n", "10", bin}, args...)...)
	} else {
		cmd = exec.CommandContext(ctx, bin, args...)
	}

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		e.setTaskError(task.ID, err)
		return
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		e.setTaskError(task.ID, err)
		return
	}
	if err := cmd.Start(); err != nil {
		e.setTaskError(task.ID, fmt.Errorf("whisper-cli: %w", err))
		return
	}

	progressRe := regexp.MustCompile(`progress\s*=\s*(\d+)%`)
	var pipeWg sync.WaitGroup
	pipeWg.Add(2)
	go func() {
		defer pipeWg.Done()
		sc := bufio.NewScanner(stdoutPipe)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if strings.HasPrefix(line, "[") && strings.Contains(line, "-->") {
				e.mu.Lock()
				e.liveLines = append(e.liveLines, line)
				if len(e.liveLines) > 100 {
					e.liveLines = e.liveLines[len(e.liveLines)-100:]
				}
				e.mu.Unlock()
				e.notify()
			}
		}
	}()
	go func() {
		defer pipeWg.Done()
		sc := bufio.NewScanner(stderrPipe)
		for sc.Scan() {
			line := sc.Text()
			if m := progressRe.FindStringSubmatch(line); len(m) == 2 {
				if pct, err := strconv.Atoi(m[1]); err == nil {
					if pct > 99 {
						pct = 99
					}
					e.mu.Lock()
					task.Pct = pct
					task.Elapsed = media.FormatTime(time.Since(start).Seconds())
					e.mu.Unlock()
					e.notify()
				}
			}
		}
	}()
	pipeWg.Wait()
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			e.setTaskStatus(task.ID, "Canceled")
		} else {
			e.setTaskError(task.ID, fmt.Errorf("whisper-cli: %w", err))
		}
		return
	}

	rawJSON, err := os.ReadFile(outBase + ".json")
	if err != nil {
		e.setTaskError(task.ID, err)
		return
	}
	segments, err := parseWhisperCppJSON(rawJSON)
	if err != nil {
		e.setTaskError(task.ID, err)
		return
	}

	var speakers []string
	if cfg.Diarize {
		speakers = diarization.DiarizeWav(wavPath, segments)
	}
	saved, err := exporters.ExportAll(task.Path, segments, speakers, task.DurationSec, cfg)
	if err != nil {
		e.setTaskError(task.ID, err)
		return
	}

	elapsed := media.FormatTime(time.Since(start).Seconds())
	e.mu.Lock()
	task.Status = "Completed"
	task.Pct = 100
	task.Elapsed = elapsed
	task.OutputFiles = saved
	if len(e.liveLines) == 0 {
		for _, seg := range segments {
			e.liveLines = append(e.liveLines, fmt.Sprintf("[%s -> %s] %s",
				media.FormatTime(seg.Start), media.FormatTime(seg.End), strings.TrimSpace(seg.Text)))
		}
		if len(e.liveLines) > 100 {
			e.liveLines = e.liveLines[len(e.liveLines)-100:]
		}
	}
	e.mu.Unlock()

	config.AppendHistory(config.HistoryItem{
		ID:          task.ID,
		Filename:    task.Filename,
		Path:        task.Path,
		DurationSec: task.DurationSec,
		DurationStr: task.DurationStr,
		Elapsed:     elapsed,
		Timestamp:   time.Now().Format("2006-01-02 15:04:05"),
		OutputFiles: saved,
		Model:       cfg.Model,
	})
}

func (e *Engine) setTaskStatus(id, status string) {
	e.mu.Lock()
	for _, t := range e.tasks {
		if t.ID == id {
			t.Status = status
			break
		}
	}
	e.mu.Unlock()
}

func (e *Engine) setTaskError(id string, err error) {
	msg := err.Error()
	if len(msg) > 45 {
		msg = msg[:45]
	}
	e.setTaskStatus(id, "Error: "+msg)
}

func runPostAction(action string) {
	switch action {
	case "sound":
		_ = exec.Command("paplay", "/usr/share/sounds/freedesktop/stereo/complete.oga").Start()
	case "suspend":
		time.AfterFunc(10*time.Second, func() {
			_ = exec.Command("systemctl", "suspend").Start()
		})
	case "shutdown":
		time.AfterFunc(10*time.Second, func() {
			_ = exec.Command("systemctl", "poweroff").Start()
		})
	}
}

func parseWhisperCppJSON(raw []byte) ([]exporters.Segment, error) {
	var parsed struct {
		Transcription []struct {
			Offsets struct {
				From int64 `json:"from"`
				To   int64 `json:"to"`
			} `json:"offsets"`
			Text string `json:"text"`
		} `json:"transcription"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	out := make([]exporters.Segment, 0, len(parsed.Transcription))
	for i, item := range parsed.Transcription {
		out = append(out, exporters.Segment{
			ID:    i + 1,
			Start: float64(item.Offsets.From) / 1000.0,
			End:   float64(item.Offsets.To) / 1000.0,
			Text:  item.Text,
		})
	}
	return out, nil
}
