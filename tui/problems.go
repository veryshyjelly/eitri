package tui

import (
	"context"
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/veryshyjelly/eitri/config"
	"github.com/veryshyjelly/eitri/core"
)

// Keep incoming problems in arrival order, not just the last member of a
// contest batch. Only the active problem owns outputs, a watcher and jobs.
const historySize = 20

// A reload may change routing for new arrivals, never for an open solution.
type sessionProblem struct {
	info     core.Info
	filename config.Filename
}

func (m Model) setProblem(info core.Info) Model {
	if len(m.history) > 0 {
		m.history[m.active].info = m.Info()
	}
	if len(m.history) == historySize {
		m.history = slices.Delete(m.history, 0, 1)
	}
	m.history = append(m.history, sessionProblem{info: info, filename: m.Config.Filename})
	m.active = len(m.history) - 1
	m.App = m.App.WithProblem(info)
	m.index = 0
	return m
}

func (m Model) switchProblem(delta int) (Model, tea.Cmd) {
	if len(m.history) < 2 {
		return m, nil
	}
	m.history[m.active].info = m.Info()
	m.active = (m.active + delta + len(m.history)) % len(m.history)
	m.App = m.App.WithProblem(m.history[m.active].info)
	m.index = 0
	return m.activate()
}

func (m Model) activate() (Model, tea.Cmd) {
	m.problemCancel()
	m.problemCtx, m.problemCancel = context.WithCancel(m.tasks.ctx)
	m.problemID++
	m.generation++
	m.notice, m.errorText = "", ""
	m.fileChanged, m.watching = false, false
	m.submissions.Clear()
	m.watch.Select("")
	return m.updatePanes(), m.prepare(m.Config.CreateFile)
}

type savedProblem struct {
	problemID uint64
	path      string
	err       error
}

func (m Model) saveProblem() tea.Cmd {
	app, id := m.problemApp(), m.problemID
	return func() tea.Msg {
		return m.tasks.do(m.tasks.ctx, func(context.Context) tea.Msg {
			path, err := app.SaveProblem()
			return savedProblem{problemID: id, path: path, err: err}
		})
	}
}

// Jump directly to the relevant pane. Repeated presses cycle through failures.
func (m Model) diagnose() Model {
	for offset := 1; offset <= len(m.Tests); offset++ {
		i := (m.index + offset) % len(m.Tests)
		test := m.Tests[i]
		switch test.Status {
		case core.WrongAnswer:
			m.mode = AnswerOutput
			m.notice = fmt.Sprintf("#%d · %s", i+1, test.Difference())
		case core.CompilationError, core.RuntimeError, core.TimeLimitExceeded:
			m.mode = InputError
			m.notice = fmt.Sprintf("#%d · %s · error output", i+1, test.Status)
		default:
			continue
		}
		m.index = i
		return m
	}
	m.notice = "No failed cases · r to run"
	return m
}
