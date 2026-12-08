package tui

import (
	"context"
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/log/v2"
	"github.com/veryshyjelly/eitri/config"
)

type reloadResult struct {
	config config.Config
	err    error
}

func (m Model) startReload() (Model, tea.Cmd) {
	if m.configPath == "" || m.reloadPending {
		return m, nil
	}
	m.reloadPending, m.reloadNotice = true, "Reloading config…"
	path, root, tasks := m.configPath, m.Root, m.tasks
	return m, func() tea.Msg {
		// Reload is session-wide: switching questions must not cancel it.
		return tasks.do(tasks.ctx, func(context.Context) tea.Msg {
			cfg, err := config.ReadConfig(path)
			if err == nil {
				err = config.Validate(cfg, root, path)
			}
			return reloadResult{config: cfg, err: err}
		})
	}
}

func (m Model) finishReload(result reloadResult) Model {
	m.reloadPending = false
	if result.err == nil {
		m.Config = result.config
		m.reloadNotice = "Config reloaded"
		return m
	}
	log.Error("reload config", "err", result.err)
	detail := result.err.Error()
	var invalid *config.ValidationError
	if errors.As(result.err, &invalid) && len(invalid.Issues) > 0 {
		issue := invalid.Issues[0]
		detail = issue.Path + ": " + issue.Message
	}
	line, _, _ := strings.Cut(detail, "\n")
	m.reloadNotice = "Reload failed: " + line
	return m
}
