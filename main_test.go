package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/veryshyjelly/eitri/core"
)

// Use the test executable for both the real CLI entry point (including exits)
// and a portable sample program that reads the generated linked source.
func TestCLIHelper(t *testing.T) {
	i := slices.Index(os.Args, "--")
	if i < 0 {
		return
	}
	switch os.Args[i+1] {
	case "cli":
		os.Args = append([]string{"eitri"}, os.Args[i+2:]...)
		main()
		os.Exit(0)
	case "judge":
		data, err := os.ReadFile("linked.txt")
		if err != nil || string(data) != "linked:original" {
			os.Exit(3)
		}
		_, _ = io.Copy(os.Stdout, os.Stdin)
		os.Exit(0)
	}
}

func TestCheckCLI(t *testing.T) {
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	configPath := filepath.Join(t.TempDir(), "workspace.yml")
	source := filepath.Join(root, "solution.txt")
	problem := filepath.Join(t.TempDir(), "problem.json")
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(configPath, fmt.Sprintf(`filename:
  rules:
    - site: example.org
      regex: '.*'
      template: solution.txt
code:
  modifier: 'linked:{{.Code}}'
compiler:
  source: linked.txt
  run: '"%s" -test.run=^TestCLIHelper$ -- judge'
editor: nonexistent-editor
create_file: true
template:
  source: base.txt
`, strings.ReplaceAll(filepath.ToSlash(exe), "'", "''")))
	write(filepath.Join(root, "base.txt"), "do not create")
	write(source, "original")
	const good = `{"name":"A","url":"https://example.org/a","tests":[{"input":"yes\n","output":"yes"},{"input":"no","output":"no"}]}`
	write(problem, good)
	invoke := func(stdin string, want int, args ...string) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, exe, append([]string{"-test.run=^TestCLIHelper$", "--", "cli", "--config", configPath, "--root", root}, args...)...)
		cmd.Stdin = strings.NewReader(stdin)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		data, err := cmd.Output()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != want {
			t.Fatalf("%q: expected exit %d, got %v: %s %s", args, want, err, data, stderr.String())
		}
		if len(data) > 0 && stderr.Len() != 0 {
			t.Fatalf("unexpected stderr: %s", stderr.String())
		}
		return string(data)
	}
	if got := invoke("", 0, "--problem", problem, "--check"); !strings.Contains(got, "#2  AC") {
		t.Fatal(got)
	}
	bad := strings.Replace(good, `"output":"no"`, `"output":"now"`, 1)
	var result report
	got := invoke(bad, 1, "--check", "--problem", "-", "--json")
	if err := json.Unmarshal([]byte(got), &result); err != nil || result.Status != core.WrongAnswer || len(result.Cases) != 2 || result.Cases[0].Status != core.Accepted || result.Cases[1].Detail != "line 1, column 3: expected 'w', got EOF" {
		t.Fatalf("%v %s", err, got)
	}
	for _, input := range []string{`{}`, `{"name":"none","url":"https://example.org"}`, strings.Replace(good, `"tests"`, `"interactive":true,"tests"`, 1)} {
		if output := invoke(input, 1, "--check", "--problem", "-", "--json"); output != "" {
			t.Fatalf("invalid input reported as a verdict: %s", output)
		}
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	got = invoke(good, 1, "--problem", "-", "--check", "--json")
	if err := json.Unmarshal([]byte(got), &result); err != nil || result.Status != core.CompilationError || !strings.Contains(result.Error, "read source") {
		t.Fatalf("%v %s", err, got)
	}
	if _, err := os.Stat(source); !os.IsNotExist(err) {
		t.Fatal("check created source")
	}
}

func TestNoninteractiveUsageErrors(t *testing.T) {
	for _, cli := range []CLI{{Check: true}, {JSON: true}, {Problem: "-"}, {Problem: "file", Config: filepath.Join(t.TempDir(), "missing.yml")}} {
		if err := run(cli); err == nil || errors.Is(err, errCheckFailed) {
			t.Errorf("%+v: %v", cli, err)
		}
	}
}

func TestWatermelonExample(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("Python 3 not installed")
	}
	root := filepath.Join("examples", "watermelon")
	if err := run(CLI{Config: filepath.Join(root, "eitri.yml"), Root: root, Problem: filepath.Join(root, "problem.json"), Check: true}); err != nil {
		t.Fatal(err)
	}
}
