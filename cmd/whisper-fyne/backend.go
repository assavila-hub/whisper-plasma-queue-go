package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/assavila-hub/whisper-plasma-queue-go/internal/config"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/queue"
)

type Backend interface {
	Snapshot() queue.Snapshot
	UpdateConfig(cfg config.AppConfig)
	AddPaths(paths []string) int
	TogglePause() bool
	ClearCompleted()
	CancelTask(id string)
	RetryTask(id string)
	MoveTask(id string, dir int) bool
	DeleteTask(id string)
	DeleteTasks(ids []string)
	Stop()
	EngineLabel() string
}

type localBackend struct {
	eng *queue.Engine
}

func (b *localBackend) Snapshot() queue.Snapshot        { return b.eng.Snapshot() }
func (b *localBackend) UpdateConfig(c config.AppConfig) { b.eng.UpdateConfig(c) }
func (b *localBackend) AddPaths(p []string) int         { return b.eng.AddPaths(p) }
func (b *localBackend) TogglePause() bool               { return b.eng.TogglePause() }
func (b *localBackend) ClearCompleted()                 { b.eng.ClearCompleted() }
func (b *localBackend) CancelTask(id string)            { b.eng.CancelTask(id) }
func (b *localBackend) RetryTask(id string)             { b.eng.RetryTask(id) }
func (b *localBackend) MoveTask(id string, d int) bool  { return b.eng.MoveTask(id, d) }
func (b *localBackend) DeleteTask(id string)            { b.eng.DeleteTask(id) }
func (b *localBackend) DeleteTasks(ids []string)        { b.eng.DeleteTasks(ids) }
func (b *localBackend) Stop()                           { b.eng.Stop() }
func (b *localBackend) EngineLabel() string             { return "⚙️ Engine: Go + whisper.cpp" }

type httpBackend struct {
	baseURL string
	client  *http.Client
}

func newHTTPBackend(baseURL string) *httpBackend {
	return &httpBackend{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 5 * time.Second},
	}
}

func (b *httpBackend) postJSON(path string, body any, out any) {
	raw, _ := json.Marshal(body)
	resp, err := b.client.Post(b.baseURL+path, "application/json", bytes.NewReader(raw))
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if out != nil {
		_ = json.NewDecoder(resp.Body).Decode(out)
	}
}

func (b *httpBackend) Snapshot() queue.Snapshot {
	var snap queue.Snapshot
	resp, err := b.client.Get(b.baseURL + "/api/state")
	if err != nil {
		return snap
	}
	defer resp.Body.Close()
	_ = json.NewDecoder(resp.Body).Decode(&snap)
	return snap
}

func (b *httpBackend) UpdateConfig(cfg config.AppConfig) {
	b.postJSON("/api/settings", cfg, nil)
}

func (b *httpBackend) AddPaths(paths []string) int {
	var res struct {
		Added int `json:"added"`
	}
	b.postJSON("/api/add", map[string]any{"paths": paths}, &res)
	return res.Added
}

func (b *httpBackend) TogglePause() bool {
	var res struct {
		IsPaused bool `json:"is_paused"`
	}
	b.postJSON("/api/pause", map[string]any{}, &res)
	return res.IsPaused
}

func (b *httpBackend) ClearCompleted() {
	b.postJSON("/api/clear", map[string]any{}, nil)
}

func (b *httpBackend) CancelTask(id string) {
	b.postJSON("/api/task/action", map[string]any{"id": id, "action": "cancel"}, nil)
}

func (b *httpBackend) RetryTask(id string) {
	b.postJSON("/api/task/action", map[string]any{"id": id, "action": "retry"}, nil)
}

func (b *httpBackend) MoveTask(id string, dir int) bool {
	act := "down"
	if dir < 0 {
		act = "up"
	}
	var res struct {
		OK bool `json:"ok"`
	}
	b.postJSON("/api/task/action", map[string]any{"id": id, "action": act}, &res)
	return res.OK
}

func (b *httpBackend) DeleteTask(id string) {
	b.postJSON("/api/task/action", map[string]any{"id": id, "action": "delete"}, nil)
}

func (b *httpBackend) DeleteTasks(ids []string) {
	b.postJSON("/api/task/delete_many", map[string]any{"ids": ids}, nil)
}

func (b *httpBackend) Stop() {}
func (b *httpBackend) EngineLabel() string {
	return "⚙️ Engine: Python + faster-whisper"
}
