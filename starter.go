package main

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

//go:embed examples/watermelon/4-A.* examples/watermelon/problem.json
var examples embed.FS

// Keep workspace bootstrapping independent of the website build and shell.
func starterFiles(language, platform string) (map[string][]byte, error) {
	output := "solution"
	if platform == "windows" {
		output += ".exe"
	}
	var ext, build string
	run := "./" + output
	switch language {
	case "python":
		ext = "py"
		run = "python3 main.py"
		if platform == "windows" {
			run = "python main.py"
		}
	case "cpp":
		ext = "cpp"
		build = "  compile: g++\n  args: [-std=c++17, -O2, main.cpp, -o, " + output + "]\n"
	case "rust":
		ext = "rs"
		build = "  compile: rustc\n  args: [--edition=2024, -O, main.rs, -o, " + output + "]\n"
	case "ocaml":
		ext = "ml"
		build = "  compile: ocamlc\n  args: [-o, " + output + ", main.ml]\n"
	default:
		return nil, fmt.Errorf("unknown starter %q: choose cpp, python, rust or ocaml", language)
	}
	source := "4-A." + ext
	program, err := examples.ReadFile("examples/watermelon/" + source)
	if err != nil {
		return nil, err
	}
	problem, err := examples.ReadFile("examples/watermelon/problem.json")
	if err != nil {
		return nil, err
	}
	config := fmt.Sprintf(`filename:
  rules:
    - site: codeforces.com
      regex: '(?:problemset/problem|contest)/([0-9]+)(?:/problem)?/([A-Za-z0-9]+)'
      template: '{{ index .Captures 1 }}-{{ index .Captures 2 }}.%s'
template:
  source: base.%s
compiler:
  source: main.%s
%s  run: %s
create_file: true
run_on_save: true
`, ext, ext, ext, build, run)
	return map[string][]byte{"eitri.yml": []byte(config), source: program, "problem.json": problem, "base." + ext: nil}, nil
}

func initWorkspace(dir, language string) error {
	files, err := starterFiles(language, runtime.GOOS)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	// Look for conflicts before any writes. O_EXCL also covers a racing create.
	for name := range files {
		if _, err := root.Lstat(name); err == nil {
			return fmt.Errorf("%s already exists; choose a fresh directory", filepath.Join(dir, name))
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	var created []string
	for name, data := range files {
		f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err == nil {
			created = append(created, name)
			_, err = f.Write(data)
			err = errors.Join(err, f.Close())
		}
		if err != nil {
			for _, path := range created {
				err = errors.Join(err, root.Remove(path))
			}
			return fmt.Errorf("create %s: %w", name, err)
		}
	}
	fmt.Printf("Created %s workspace in %s. From that folder, run:\n  eitri --problem problem.json --check\n", language, dir)
	return nil
}
