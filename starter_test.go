package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/veryshyjelly/eitri/config"
	"github.com/veryshyjelly/eitri/core"
)

func TestStarterWorkspaces(t *testing.T) {
	for _, language := range []string{"cpp", "python", "rust", "ocaml"} {
		t.Run(language, func(t *testing.T) {
			root := t.TempDir()
			if err := initWorkspace(root, language); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "eitri.yml")
			cfg, err := config.ReadConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := config.Validate(cfg, root, path); err != nil {
				t.Fatal(err)
			}
			info, err := loadProblem(filepath.Join(root, "problem.json"))
			if err != nil {
				t.Fatal(err)
			}
			app := core.App{Root: root, Config: cfg}.WithProblem(info)
			if _, err := app.Solution(); err != nil {
				t.Fatal(err)
			}
			another := app
			another.Url = "https://codeforces.com/contest/42/problem/B"
			if err := another.CreateFile(); err != nil {
				t.Fatal(err)
			}
			tool := cfg.Compile
			if tool == "" {
				tool = strings.Fields(cfg.Run)[0]
			}
			if _, err := exec.LookPath(tool); err != nil {
				t.Skipf("%s not installed", tool)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
			defer cancel()
			tests, err := app.Run(ctx)
			if err != nil || len(tests) != 3 || core.GetFinalStatus(tests) != core.Accepted {
				t.Fatalf("%v: %+v", err, tests)
			}
		})
	}
}

func TestInitConflicts(t *testing.T) {
	files, err := starterFiles("python", runtime.GOOS)
	if err != nil {
		t.Fatal(err)
	}
	for name := range files {
		root := t.TempDir()
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte("mine"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := initWorkspace(root, "python"); err == nil {
			t.Fatal("accepted existing", name)
		}
		entries, _ := os.ReadDir(root)
		data, _ := os.ReadFile(path)
		if len(entries) != 1 || string(data) != "mine" {
			t.Fatal("modified existing workspace")
		}
	}
	if err := initWorkspace(t.TempDir(), "other"); err == nil {
		t.Fatal("unknown language accepted")
	}
}
