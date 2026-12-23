package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

const MaxProblemBytes = 4 << 20
const MaxTests = 1000

var ErrTooManyTests = errors.New("problem exceeds 1000 cases")
var ErrProblemTooLarge = errors.New("problem exceeds 4 MiB")

// UnmarshalJSON distinguishes an intentionally empty stream from a missing
// answer. This applies equally to Companion samples, saved files and POST /tests.
func (t *Test) UnmarshalJSON(data []byte) error {
	var fields struct {
		Input  *string `json:"input"`
		Output *string `json:"output"`
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if fields.Input == nil || fields.Output == nil {
		return errors.New("input and output must both be strings (empty strings are allowed)")
	}
	*t = Test{Input: *fields.Input, Output: *fields.Output}
	return nil
}

// ReadProblem accepts one Companion payload, ignoring unrelated extension fields.
func ReadProblem(r io.Reader) (Info, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxProblemBytes+1))
	if err != nil {
		return Info{}, err
	}
	if len(data) > MaxProblemBytes {
		return Info{}, ErrProblemTooLarge
	}
	var info Info
	if err := json.Unmarshal(data, &info); err != nil {
		return Info{}, fmt.Errorf("invalid problem JSON: %w", err)
	}
	if strings.TrimSpace(info.Name) == "" || strings.ContainsFunc(info.Name, unicode.IsControl) {
		return Info{}, errors.New("problem requires a nonempty single-line name")
	}
	u, err := url.Parse(info.Url)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return Info{}, errors.New("problem requires an HTTP(S) URL without credentials")
	}
	if info.TimeLimit > uint64(24*time.Hour/time.Millisecond) {
		return Info{}, errors.New("problem time limit exceeds 24 hours")
	}
	if len(info.Tests) > MaxTests {
		return Info{}, ErrTooManyTests
	}
	return info, nil
}

// WithProblem starts a fresh judgement; wire output is the expected answer,
// never an observed result from a previous run.
func (app App) WithProblem(info Info) App {
	app.Problem = Problem{
		Title: info.Name, Group: info.Group, Url: info.Url, Interactive: info.Interactive,
		MemoryLimit: info.MemoryLimit, TimeLimit: info.TimeLimit,
	}
	app.Status = NotAvailable
	app.Tests = make([]Testcase, len(info.Tests))
	for i, t := range info.Tests {
		app.Tests[i] = Testcase{Input: t.Input, Answer: t.Output, Status: NotAvailable}
	}
	return app
}

func (app App) Info() Info {
	info := Info{
		Name: app.Title, Group: app.Group, Url: app.Url, Interactive: app.Interactive,
		MemoryLimit: app.MemoryLimit, TimeLimit: app.TimeLimit, Tests: make([]Test, len(app.Tests)),
	}
	for i, t := range app.Tests {
		info.Tests[i] = Test{Input: t.Input, Output: t.Answer}
	}
	return info
}

// CheckAddition bounds even empty cases. Use the compact snapshot encoding so
// accepted additions remain exportable, including quotes and control characters.
func (app App) CheckAddition(test Test) error {
	if len(app.Tests) >= MaxTests {
		return ErrTooManyTests
	}
	if len(test.Input)+len(test.Output) > MaxProblemBytes {
		return ErrProblemTooLarge
	}
	info := app.Info()
	info.Tests = append(info.Tests, test)
	_, err := encodeProblem(info, false)
	return err
}

func encodeProblem(info Info, pretty bool) ([]byte, error) {
	var data bytes.Buffer
	encoder := json.NewEncoder(&data)
	encoder.SetEscapeHTML(false)
	if pretty {
		encoder.SetIndent("", "  ")
	}
	if err := encoder.Encode(info); err != nil {
		return nil, err
	}
	if data.Len() > MaxProblemBytes {
		if pretty {
			return encodeProblem(info, false)
		}
		// The encoder appends one optional newline.
		if data.Len() == MaxProblemBytes+1 {
			return data.Bytes()[:MaxProblemBytes], nil
		}
		return nil, ErrProblemTooLarge
	}
	return data.Bytes(), nil
}

// SaveProblem writes a new, private snapshot. Never replace a previous snapshot
// (it may have been edited by hand), even when source basenames coincide.
func (app App) SaveProblem() (string, error) {
	name, err := app.FileName()
	if err != nil {
		return "", err
	}
	data, err := encodeProblem(app.Info(), true)
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(app.Root)
	if err != nil {
		return "", err
	}
	defer root.Close()
	if err := root.MkdirAll(".eitri", 0700); err != nil {
		return "", err
	}
	base := filepath.Base(name)
	for n := 1; ; n++ {
		stem := base
		if n > 1 {
			stem = fmt.Sprintf("%s-%d", base, n)
		}
		path := filepath.Join(".eitri", stem+".json")
		f, err := root.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(data)
		if err = errors.Join(err, f.Close()); err != nil {
			_ = root.Remove(path)
			return "", err
		}
		return path, nil
	}
}
