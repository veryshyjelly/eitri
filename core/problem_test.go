package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestProblemRoundTrip(t *testing.T) {
	info, err := ReadProblem(strings.NewReader(`{"name":"A","url":"https://example.com/problem/one","timeLimit":900,"memoryLimit":32,"interactive":true,"group":"abc","tests":[{"input":"","output":"\n"}],"batch":{"size":2}}`))
	if err != nil {
		t.Fatal(err)
	}
	app := fixtureApp(t).WithProblem(info)
	app.Tests[0].Output = "must not persist"
	app.Tests[0].Status = WrongAnswer
	first, err := app.SaveProblem()
	if err != nil {
		t.Fatal(err)
	}
	app.Tests = append(app.Tests, Testcase{Input: "2", Answer: "two"})
	second, err := app.SaveProblem()
	if err != nil || first == second {
		t.Fatalf("%q %q %v", first, second, err)
	}
	for _, name := range []string{first, second} {
		if name == second {
			info.Tests = append(info.Tests, Test{Input: "2", Output: "two"})
		}
		data, err := os.ReadFile(filepath.Join(app.Root, name))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "must not persist") {
			t.Fatal("snapshot leaked output")
		}
		got, err := ReadProblem(strings.NewReader(string(data)))
		if err != nil || !reflect.DeepEqual(got, info) {
			t.Fatalf("%+v %v", got, err)
		}
	}
}

func TestInvalidProblems(t *testing.T) {
	for _, bad := range []string{`null`, `{}`, `{"input":null,"output":""}`, `{"input":""}`, `{"output":"a"}`} {
		if _, err := ReadProblem(strings.NewReader(`{"name":"A","url":"https://example.org","tests":[` + bad + `]}`)); err == nil {
			t.Fatal(bad)
		}
	}
	for _, bad := range []string{`{"name":"A","url":"https://example.org"}{}`, `{"name":"A\nB","url":"https://example.org"}`, `{"name":"A","url":"https://example.org","timeLimit":86400001}`} {
		if _, err := ReadProblem(strings.NewReader(bad)); err == nil {
			t.Fatal(bad)
		}
	}
	if _, err := ReadProblem(strings.NewReader(strings.Repeat(" ", MaxProblemBytes+1))); !errors.Is(err, ErrProblemTooLarge) {
		t.Fatal(err)
	}
}

func TestSolutionStaysInRoot(t *testing.T) {
	app := fixtureApp(t)
	app.Rules[0].Template = "{{.Title}}.txt"
	outside := t.TempDir()
	for _, name := range []string{"../outside", filepath.Join(outside, "a")} {
		app.Title = name
		if _, err := app.FileName(); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if err := os.Symlink(outside, filepath.Join(app.Root, "jump")); err != nil {
		t.Skip(err)
	}
	app.Title = "jump/file"
	app.Editor = "editor {{.Filename}}"
	if err := app.CreateFile(); err == nil {
		t.Fatal("created outside root")
	}
	if err := os.WriteFile(filepath.Join(outside, "file.txt"), []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Solution(); err == nil {
		t.Fatal("read outside root")
	}
	if _, err := app.EditorCommand(context.Background()); err == nil {
		t.Fatal("opened outside root")
	}
}

func TestDifference(t *testing.T) {
	for _, tt := range []struct{ want, got, diff string }{
		{"  42\n", "42", ""}, {"a\n界 b", "a\n界\tb", `line 2, column 2: expected ' ', got '\t'`},
		{"one", "one\ntwo", `line 1, column 4: expected EOF, got '\n'`},
		{"22", "2", `line 1, column 2: expected '2', got EOF`},
		{"é", "ê", `line 1, column 1: expected 'é', got 'ê'`},
		{"x", "\xff", `line 1, column 1: expected 'x', got \xff`},
	} {
		tc := Testcase{Answer: tt.want, Output: tt.got}
		if got := tc.Difference(); got != tt.diff {
			t.Errorf("%q != %q", got, tt.diff)
		}
	}
}

func TestSnapshotBound(t *testing.T) {
	app := fixtureApp(t)
	app.Tests = []Testcase{{Input: strings.Repeat("<", MaxProblemBytes-190)}}
	name, err := app.SaveProblem()
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(filepath.Join(app.Root, name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info, err := ReadProblem(file)
	if err != nil || len(info.Tests) != 1 || info.Tests[0].Input != app.Tests[0].Input {
		t.Fatalf("snapshot lost large input: %v", err)
	}
	app.Tests[0].Input += strings.Repeat("x", 200)
	if _, err := app.SaveProblem(); !errors.Is(err, ErrProblemTooLarge) {
		t.Fatal(err)
	}
}

func TestCaseCountBudget(t *testing.T) {
	for _, n := range []int{MaxTests, MaxTests + 1} {
		tests := strings.Repeat(`{"input":"","output":""},`, n)
		info, err := ReadProblem(strings.NewReader(`{"name":"A","url":"https://example.com","tests":[` + strings.TrimSuffix(tests, ",") + `]}`))
		if n == MaxTests && (err != nil || len(info.Tests) != n) || n > MaxTests && !errors.Is(err, ErrTooManyTests) {
			t.Fatalf("%d tests: %v", n, err)
		}
	}
}
