package main

import (
	"context"

	"github.com/assavila-hub/whisper-plasma-queue-go/internal/config"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/ollama"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/queue"
)

type App struct {
	ctx    context.Context
	engine *queue.Engine
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.engine = queue.NewEngine(nil)
}

func (a *App) shutdown(ctx context.Context) {
	if a.engine != nil {
		a.engine.Stop()
	}
}

func (a *App) GetSnapshot() queue.Snapshot {
	return a.engine.Snapshot()
}

func (a *App) AddPaths(paths []string) int {
	return a.engine.AddPaths(paths)
}

func (a *App) TogglePause() bool {
	return a.engine.TogglePause()
}

func (a *App) ClearCompleted() {
	a.engine.ClearCompleted()
}

func (a *App) CancelTask(id string) {
	a.engine.CancelTask(id)
}

func (a *App) RetryTask(id string) {
	a.engine.RetryTask(id)
}

func (a *App) UpdateConfig(cfg config.AppConfig) {
	a.engine.UpdateConfig(cfg)
}

func (a *App) ListOllamaModels(url string) []string {
	return ollama.ListModels(url)
}

func (a *App) SummarizeTranscript(url, model, text string) (string, error) {
	return ollama.Summarize(url, model, text)
}

func (a *App) GetHistory() []config.HistoryItem {
	return config.LoadHistory()
}
