package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veryshyjelly/eitri/core"
	"github.com/veryshyjelly/eitri/watcher"
)

func TestContestSession(t *testing.T) {
	m := testModel(t)
	m = m.addTestCase(core.Test{Input: "custom", Output: "keep"})
	m.Tests[0].Output = "discard"
	m.Tests[0].Status = core.WrongAnswer
	oldCtx, oldID := m.problemCtx, m.generation
	updated, _ := m.Update(core.Info{Name: "Two", Url: "https://example.com/two"})
	m = updated.(Model)
	if oldCtx.Err() == nil || m.Title != "Two" || m.Status != core.NotAvailable {
		t.Fatal("did not cancel previous problem")
	}
	m, prepare := press(m, '[')
	if m.Title != "One" || len(m.Tests) != 3 || m.Tests[2].Answer != "keep" || m.Tests[0].Output != "" || m.Tests[0].Status != core.NotAvailable {
		t.Fatalf("bad restore: %+v", m.Tests)
	}
	if got := prepare().(prepared); got.path != "one.txt" || got.err != nil {
		t.Fatalf("%+v", got)
	}
	updated, _ = m.Update(runResult{generation: oldID, tests: []core.Testcase{{Status: core.Accepted}}})
	m = updated.(Model)
	if len(m.Tests) != 3 {
		t.Fatal("old result installed after return")
	}
	m, _ = press(m, ']')
	if m.Title != "Two" {
		t.Fatal(m.Title)
	}
	for i := range historySize + 1 {
		updated, _ = m.Update(core.Info{Name: fmt.Sprint(i), Url: fmt.Sprintf("https://example.com/%d", i)})
		m = updated.(Model)
	}
	m, _ = press(m, ']')
	if len(m.history) != historySize || m.Title != "1" {
		t.Fatalf("eviction: %d %s", len(m.history), m.Title)
	}
}

func TestSaveShortcut(t *testing.T) {
	m := testModel(t)
	m, cmd := press(m, 's')
	if _, err := os.Stat(filepath.Join(m.Root, ".eitri")); !os.IsNotExist(err) {
		t.Fatal("synchronous save")
	}
	m = m.addTestCase(core.Test{Input: "added later"})
	result := cmd().(savedProblem)
	if result.err != nil {
		t.Fatal(result.err)
	}
	updated, _ := m.Update(result)
	m = updated.(Model)
	if !strings.Contains(m.notice, result.path) {
		t.Fatal(m.notice)
	}
	f, err := os.Open(filepath.Join(m.Root, result.path))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	info, err := core.ReadProblem(f)
	if err != nil || len(info.Tests) != 2 || info.Tests[0].Output != "one" {
		t.Fatalf("%+v %v", info, err)
	}
	updated, _ = m.Update(core.Info{Name: "Other", Url: "https://example.com/other"})
	updated, _ = updated.Update(result)
	if updated.(Model).notice != "" {
		t.Fatal("stale notice")
	}
}

func TestDiagnoseAndInvalidate(t *testing.T) {
	m := testModel(t)
	m.Tests[0].Status = core.RuntimeError
	m.Tests[0].Error = "diagnostic"
	m.Tests[1].Status = core.WrongAnswer
	m.Tests[1].Output = "twe"
	m.Status = core.RuntimeError
	m, _ = press(m, 'd')
	if m.index != 1 || m.mode != AnswerOutput || !strings.Contains(m.notice, "column 3") || !strings.Contains(m.View().Content, "column 3") {
		t.Fatal(m.notice)
	}
	m, _ = press(m, 'd')
	if m.index != 0 || m.mode != InputError || !strings.Contains(m.rightViewPort.GetContent(), "diagnostic") {
		t.Fatal("no runtime diagnostic")
	}
	updated, _ := m.Update(watcher.Changed{Path: filepath.Join(m.Root, "one.txt")})
	m = updated.(Model)
	if m.Tests[0].Status != core.NotAvailable || m.Tests[1].Output != "" || m.notice != "" || strings.Contains(m.rightViewPort.GetContent(), "diagnostic") {
		t.Fatal("stale results after edit")
	}
	m.Interactive = true
	if _, cmd := m.startRun(); cmd != nil {
		t.Fatal("scheduled interactive problem")
	}
}

func TestTerminalDataIsNotMarkup(t *testing.T) {
	m := testModel(t)
	m.Tests[0].Input = "safe\x1b]0;hostile\x07"
	m = m.updatePanes()
	if strings.Contains(m.leftViewPort.GetContent(), "\x1b]") || !strings.Contains(m.Tests[0].Input, "\x1b]") {
		t.Fatal("control sequence passed through or judge data changed")
	}
	m.Tests = make([]core.Testcase, 10000)
	m.index = len(m.Tests) - 1
	view := m.View().Content
	if !strings.Contains(view, "#10000/10000") || strings.Count(view, "○") > m.width/2 || !strings.Contains(view, "●") {
		t.Fatal(view)
	}
}

func TestAdditionLimitPreservesVerdict(t *testing.T) {
	m := testModel(t)
	m.Status = core.Accepted
	id := m.generation
	for _, tests := range [][]core.Testcase{make([]core.Testcase, core.MaxTests), {{Input: strings.Repeat("\n", core.MaxProblemBytes/2)}}} {
		m.Tests = tests
		reply := make(chan error, 1)
		updated, _ := m.Update(AddTestCaseRequest{Context: t.Context(), Reply: reply})
		got := updated.(Model)
		if <-reply == nil || got.Status != core.Accepted || got.generation != id || len(got.Tests) != len(tests) {
			t.Fatal("over-budget case invalidated active run")
		}
	}
}
