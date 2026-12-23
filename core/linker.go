package core

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Library is a named snippet exposed to code.modifier templates.
type Library struct{ Name, Content string }

func sortedKeys[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}

// linkFiles compiles each detection expression once, then visits only reachable
// snippets. Sorted roots and edges give reproducible dependency-first order.
func linkFiles(source string, files map[string]string, pattern string) ([]Library, error) {
	if len(files) == 0 {
		return nil, nil
	}
	expression, err := parseTemplate("lib.regex", pattern)
	if err != nil {
		return nil, fmt.Errorf("lib.regex: %w", err)
	}
	names := sortedKeys(files)
	expressions := make(map[string]*regexp.Regexp, len(names))
	for _, name := range names {
		text, err := executeTemplate(expression, map[string]any{"Name": name})
		if err != nil {
			return nil, err
		}
		re, err := regexp.Compile(text)
		if err != nil {
			return nil, fmt.Errorf("lib.regex for %q: %w", name, err)
		}
		expressions[name] = re
	}
	state := make(map[string]uint8, len(names))
	var order []Library
	var stack []string
	var visit func(string) error
	visit = func(name string) error {
		if state[name] == 2 {
			return nil
		}
		if state[name] == 1 {
			start := slices.Index(stack, name)
			chain := append(slices.Clone(stack[start:]), name)
			return fmt.Errorf("cyclic library dependency: %s", strings.Join(chain, " -> "))
		}
		state[name] = 1
		stack = append(stack, name)
		for _, dep := range names {
			if expressions[dep].MatchString(files[name]) {
				if err := visit(dep); err != nil {
					return err
				}
			}
		}
		stack = stack[:len(stack)-1]
		state[name] = 2
		order = append(order, Library{Name: name, Content: files[name]})
		return nil
	}
	for _, name := range names {
		if expressions[name].MatchString(source) {
			if err := visit(name); err != nil {
				return nil, err
			}
		}
	}
	return order, nil
}

// Solution reads the source once and renders the linked submission. Time remains
// available to custom templates; templates using it intentionally vary over time.
func (app App) Solution() (string, error) {
	name, err := app.FileName()
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(app.Root)
	if err != nil {
		return "", err
	}
	defer root.Close()
	if _, err := sourceExists(root, name); err != nil {
		return "", err
	}
	source, err := root.ReadFile(name)
	if err != nil {
		return "", fmt.Errorf("read source: %w", err)
	}
	files, err := app.libraries()
	if err != nil {
		return "", err
	}
	text := string(source)
	libraries, err := linkFiles(text, files, app.Lib.Regex)
	if err != nil {
		return "", err
	}
	var headers []string
	seen := make(map[string]bool)
	addHeaders := func(text string) error {
		header, err := extractBlock(text, "head", "")
		if err != nil {
			return err
		}
		for _, line := range strings.Split(header, "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !seen[line] {
				seen[line] = true
				headers = append(headers, line)
			}
		}
		return nil
	}
	for i := range libraries {
		if err := addHeaders(libraries[i].Content); err != nil {
			return "", fmt.Errorf("library %s: %w", libraries[i].Name, err)
		}
		content, err := extractBlock(libraries[i].Content, "code", libraries[i].Content)
		if err != nil {
			return "", fmt.Errorf("library %s: %w", libraries[i].Name, err)
		}
		libraries[i].Content = content
	}
	if err := addHeaders(text); err != nil {
		return "", fmt.Errorf("source: %w", err)
	}
	code, err := extractBlock(text, "code", text)
	if err != nil {
		return "", fmt.Errorf("source: %w", err)
	}
	modifier := app.Code.Modifier
	if modifier == "" {
		modifier = "{{ .Code }}"
	}
	return render("code.modifier", modifier, map[string]any{
		"Author": app.Author, "Url": app.Url, "Time": time.Now().Format("2006/01/02 15:04"),
		"LibFiles": libraries, "Header": strings.Join(headers, "\n"), "Code": code,
	})
}
