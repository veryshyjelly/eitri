package tui

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/veryshyjelly/eitri/core"
	"github.com/veryshyjelly/eitri/server"
	"github.com/veryshyjelly/eitri/watcher"
)

const replacementConfig = `author: new author
filename:
  rules:
    - site: example.com
      regex: '/(\w+)$'
      template: 'new/{{ index .Captures 1 }}.txt'
compiler:
  source: source.txt
  run: new-runner
code:
  modifier: 'linked: {{ .Code }}'
run_on_save: true
`

func writeReloadConfig(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestReloadConfigKeepsProblem(t *testing.T) {
	m := testModel(t)
	m.configPath = filepath.Join(t.TempDir(), "custom.yml")
	m = m.addTestCase(core.Test{Input: "custom", Output: "expected"})
	m.index, m.mode, m.fileChanged = 2, InputOutput, true
	m.Tests[2].Output, m.Tests[2].Status = "wrong", core.WrongAnswer
	m.Status = core.WrongAnswer
	m.submissions.Publish(server.Submission{SourceCode: "previous submission"})
	m = m.updatePanes()
	before := m

	m, reload := press(m, 'R')
	if reload == nil || !m.reloadPending || !reflect.DeepEqual(m.Config, before.Config) {
		t.Fatal("reload did not queue without changing config")
	}
	// The file doesn't exist until after Update returns: the command reads it.
	writeReloadConfig(t, m.configPath, replacementConfig)
	_, duplicate := press(m, 'R')
	if duplicate != nil {
		t.Fatal("duplicate reload was queued")
	}
	updated, cmd := m.Update(reload())
	m = updated.(Model)
	if cmd != nil || m.reloadPending || m.Compiler.Run != "new-runner" || !m.RunOnSave {
		t.Fatalf("reload did not apply the new config: %s", m.reloadNotice)
	}
	if m.Problem != before.Problem || m.Status != before.Status || !slices.Equal(m.Tests, before.Tests) ||
		m.index != before.index || m.mode != before.mode || m.fileChanged != before.fileChanged ||
		m.generation != before.generation || m.problemID != before.problemID || m.problemCtx != before.problemCtx {
		t.Fatal("reload changed the active problem state")
	}
	view := m.View().Content
	if !strings.Contains(view, m.Title) || !strings.Contains(view, "Config reloaded") {
		t.Fatal("reload notice hid the problem title or was not rendered")
	}

	path := filepath.Join(m.Root, "one.txt")
	writeReloadConfig(t, path, "active solution")
	m, copy := press(m, 'c')
	result := copy().(copyResult)
	if result.err != nil || result.submission.SourceCode != "linked: active solution" || result.submission.FileName != "one.txt" {
		t.Fatalf("copy did not use new settings with active file: %+v", result)
	}
	_, cmd = m.Update(watcher.Changed{Path: filepath.Join(m.Root, "new", "one.txt")})
	if cmd != nil {
		t.Fatal("save at a different path triggered a run")
	}
	updated, cmd = m.Update(watcher.Changed{Path: path})
	if cmd == nil || updated.(Model).Status != core.Running {
		t.Fatal("save at the active path did not use reloaded run_on_save")
	}
	_, prepare := m.Update(core.Info{Name: "Next", Url: "https://example.com/next"})
	p := prepare().(prepared)
	if p.err != nil || p.path != filepath.Join("new", "next.txt") {
		t.Fatalf("next problem didn't use the new filename rules: %+v", p)
	}
}

func TestReloadRejectsInvalidConfig(t *testing.T) {
	for _, tt := range []struct {
		name, content, detail string
	}{
		{"unreadable", "", "Reload failed:"},
		{"malformed", "compiler: [broken", "Reload failed:"},
		{"invalid", strings.Replace(replacementConfig, "run: new-runner", "run: ''", 1), "compiler.run"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := testModel(t)
			m.configPath = filepath.Join(t.TempDir(), "custom.yml")
			if tt.content != "" {
				writeReloadConfig(t, m.configPath, tt.content)
			}
			old := m.Config
			m, reload := press(m, 'R')
			updated, cmd := m.Update(reload())
			m = updated.(Model)
			if cmd != nil || m.reloadPending || !reflect.DeepEqual(m.Config, old) || !strings.Contains(m.reloadNotice, tt.detail) {
				t.Fatalf("failed reload changed the config or lost the diagnostic: %q", m.reloadNotice)
			}
			if _, retry := press(m, 'R'); retry == nil {
				t.Fatal("cannot retry reload")
			}
		})
	}
}

func TestReloadConfigAcrossViews(t *testing.T) {
	m := testModel(t)
	m.Problem, m.Tests = core.Problem{}, nil
	m.configPath = filepath.Join(t.TempDir(), "custom.yml")
	writeReloadConfig(t, m.configPath, replacementConfig)
	var view tea.Model = NewSplash(m)
	view, _ = view.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	view, reload := view.Update(tea.KeyPressMsg{Code: 'r', Mod: tea.ModShift})
	if reload == nil {
		t.Fatal("splash didn't recognize reload")
	}
	view, _ = view.Update(reload())
	if !strings.Contains(view.View().Content, "Config reloaded") {
		t.Fatal("splash didn't show the reload result")
	}
	view, _ = view.Update(core.Info{Name: "Arrived", Url: "https://example.com/arrived"})
	m = view.(Model)
	if m.Author != "new author" {
		t.Fatal("splash didn't apply the new config")
	}

	m, reload = press(m, 'R')
	view, _ = m.Update(core.Info{Name: "Replacement", Url: "https://example.com/replacement"})
	form := NewAddTestCase(view.(Model))
	view, _ = form.Update(reload())
	m = view.(*AddTestCase).parent
	if m.reloadPending || m.reloadNotice != "Config reloaded" || m.Title != "Replacement" {
		t.Fatalf("reload was dropped during problem or view change: %s", m.reloadNotice)
	}
}

func TestReloadPreservesHistoryRouting(t *testing.T) {
	m := testModel(t)
	m.configPath = filepath.Join(t.TempDir(), "eitri.yml")
	writeReloadConfig(t, m.configPath, replacementConfig)
	m, reload := press(m, 'R')
	updated, _ := m.Update(reload())
	m = updated.(Model)
	updated, _ = m.Update(core.Info{Name: "Second", Url: "https://example.com/two"})
	m = updated.(Model)
	for _, tc := range []struct {
		key  rune
		file string
	}{{'[', "one.txt"}, {']', filepath.Join("new", "two.txt")}} {
		var cmd tea.Cmd
		m, cmd = press(m, tc.key)
		if got := cmd().(prepared); got.err != nil || got.path != tc.file {
			t.Fatalf("after %c: %+v", tc.key, got)
		}
	}
}
