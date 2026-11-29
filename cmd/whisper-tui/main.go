package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/assavila-hub/whisper-plasma-queue-go/internal/queue"
)

type tickMsg time.Time

type model struct {
	engine   *queue.Engine
	selected int
	adding   bool
	input    string
	status   string
}

func tickCmd() tea.Cmd {
	return tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Init() tea.Cmd {
	return tickCmd()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	snap := m.engine.Snapshot()

	switch msg := msg.(type) {
	case tickMsg:
		return m, tickCmd()
	case tea.KeyMsg:
		if m.adding {
			switch msg.String() {
			case "esc":
				m.adding = false
				m.input = ""
			case "enter":
				n := m.engine.AddPaths([]string{m.input})
				m.status = fmt.Sprintf("Added %d file(s)", n)
				m.adding = false
				m.input = ""
			case "backspace":
				if len(m.input) > 0 {
					m.input = m.input[:len(m.input)-1]
				}
			default:
				if len(msg.Runes) > 0 {
					m.input += string(msg.Runes)
				}
			}
			return m, nil
		}

		switch msg.String() {
		case "q", "ctrl+c":
			m.engine.Stop()
			return m, tea.Quit
		case "up", "k":
			if m.selected > 0 {
				m.selected--
			}
		case "down", "j":
			if m.selected < len(snap.Tasks)-1 {
				m.selected++
			}
		case "a":
			m.adding = true
			m.input = ""
		case "p":
			paused := m.engine.TogglePause()
			if paused {
				m.status = "Queue paused"
			} else {
				m.status = "Queue resumed"
			}
		case "c":
			m.engine.ClearCompleted()
			m.status = "Cleared completed tasks"
		case "x":
			if len(snap.Tasks) > 0 && m.selected < len(snap.Tasks) {
				m.engine.CancelTask(snap.Tasks[m.selected].ID)
				m.status = "Cancel requested"
			}
		case "r":
			if len(snap.Tasks) > 0 && m.selected < len(snap.Tasks) {
				m.engine.RetryTask(snap.Tasks[m.selected].ID)
				m.status = "Queued for retry"
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	snap := m.engine.Snapshot()
	var b strings.Builder

	stateStr := "RUNNING"
	if snap.IsPaused {
		stateStr = "PAUSED"
	}
	b.WriteString(fmt.Sprintf("🎙️ Whisper AI - GO (TUI) | Model: %s | %s\n", snap.Config.Model, stateStr))
	b.WriteString(strings.Repeat("─", 78) + "\n")
	b.WriteString(fmt.Sprintf("  %-30s %-9s %-7s %-5s %-18s\n", "FILE", "SIZE", "DUR", "PCT", "STATUS"))

	if len(snap.Tasks) == 0 {
		b.WriteString("  (Queue empty — press [a] to add file or folder)\n")
	} else {
		for i, t := range snap.Tasks {
			cursor := " "
			if i == m.selected {
				cursor = ">"
			}
			name := t.Filename
			if len(name) > 29 {
				name = name[:29]
			}
			b.WriteString(fmt.Sprintf("%s %-30s %-9s %-7s %3d%%  %-18s\n",
				cursor, name, t.SizeStr, t.DurationStr, t.Pct, t.Status))
		}
	}

	b.WriteString(strings.Repeat("─", 78) + "\n")
	if m.adding {
		b.WriteString(fmt.Sprintf("Add path: %s_\n", m.input))
	} else {
		b.WriteString("[a] Add  [p] Pause  [r] Retry  [x] Cancel  [c] Clear  [q] Quit\n")
	}
	if m.status != "" {
		b.WriteString("Status: " + m.status + "\n")
	}
	return b.String()
}

func main() {
	eng := queue.NewEngine(nil)
	if len(os.Args) > 1 {
		eng.AddPaths(os.Args[1:])
	}
	p := tea.NewProgram(model{engine: eng, status: "Ready"})
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
