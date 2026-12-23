package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/log/v2"
	"github.com/alecthomas/kong"
	"github.com/veryshyjelly/eitri/config"
	"github.com/veryshyjelly/eitri/core"
	"github.com/veryshyjelly/eitri/server"
	"github.com/veryshyjelly/eitri/templates"
	"github.com/veryshyjelly/eitri/tui"
	"github.com/veryshyjelly/eitri/watcher"
)

// version is set from the release tag by the package builders.
var version = "dev"

// CLI represents the command-line interface arguments and flags for the application.
type CLI struct {
	Config   string `help:"Path to the configuration file." default:"./eitri.yml" short:"c"`
	Root     string `help:"Project root directory." default:"." short:"C" type:"existingdir"`
	Init     string `help:"Create a runnable workspace in --root: cpp, python, rust or ocaml." placeholder:"LANG"`
	Problem  string `help:"Open a saved Companion problem offline (use - for stdin with --check)." placeholder:"FILE"`
	Check    bool   `help:"Judge --problem once without UI, editor or file creation. Exit 0 only for AC."`
	JSON     bool   `help:"Print a machine-readable --check report."`
	Vertical bool   `help:"Open in vertical mode." short:"l"`
	Version  bool   `help:"Show version information." short:"v"`
	Debug    bool   `help:"Show debug information." short:"d"`
}

func main() {
	var cli CLI
	kong.Parse(&cli, kong.Name("eitri"), kong.Description("Competitive programming companion."))
	if err := run(cli); err != nil {
		if !errors.Is(err, errCheckFailed) {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
}

func run(cli CLI) error {
	if cli.Version {
		fmt.Println("eitri version " + version)
		return nil
	}
	if cli.Init != "" {
		if cli.Problem != "" || cli.Check || cli.JSON || cli.Config != "./eitri.yml" {
			return errors.New("use --init LANG with an optional --root, not --config, --problem, --check or --json")
		}
		return initWorkspace(cli.Root, cli.Init)
	}
	if cli.JSON && !cli.Check {
		return errors.New("--json requires --check")
	}
	if cli.Check && cli.Problem == "" {
		return errors.New("--check requires --problem FILE")
	}
	if cli.Problem == "-" && !cli.Check {
		return errors.New("reading --problem from stdin requires --check")
	}
	configPath, err := filepath.Abs(cli.Config)
	if err != nil {
		return fmt.Errorf("resolve config path: %w", err)
	}
	cfg, err := config.ReadConfig(configPath)
	if os.IsNotExist(err) && cli.Problem == "" {
		return createStarter(cli.Config, cli.Root)
	}
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	root, err := filepath.Abs(cli.Root)
	if err != nil {
		return err
	}
	if err := config.Validate(cfg, root, configPath); err != nil {
		return err
	}
	var info core.Info
	if cli.Problem != "" {
		info, err = loadProblem(cli.Problem)
		if err != nil {
			return fmt.Errorf("read problem %q: %w", cli.Problem, err)
		}
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if cli.Check {
		app := core.App{Root: root, Config: cfg}
		return check(ctx, app.WithProblem(info), os.Stdout, cli.JSON)
	}
	logPath := filepath.Join(os.TempDir(), "eitri.log")
	logFile, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}
	defer logFile.Close()
	log.SetOutput(logFile)
	if cli.Debug {
		log.SetLevel(log.DebugLevel)
	} else {
		log.SetLevel(log.InfoLevel)
	}
	watch := watcher.New()
	submissions := &server.Submissions{}
	orientation := tui.Horizontal
	if cli.Vertical {
		orientation = tui.Vertical
	}
	model := tui.NewModel(ctx, root, configPath, cfg, orientation, watch, submissions)
	defer model.Close()
	p := tea.NewProgram(tui.NewSplash(model), tea.WithContext(ctx))
	var wg sync.WaitGroup
	defer func() { cancel(); wg.Wait() }()
	failures := make(chan error, 1)
	if cli.Problem != "" {
		wg.Go(func() { p.Send(info) })
	} else {
		listener, err := net.Listen("tcp", "127.0.0.1:6174")
		if err != nil {
			return fmt.Errorf("listen for Competitive Companion: %w", err)
		}
		defer listener.Close()
		srv := newServer(ctx, listener.Addr().String(), submissions, p, &wg)
		wg.Go(func() {
			if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
				failures <- err
				cancel()
			}
		})
		defer func() {
			cancel()
			shutdownCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
			defer stop()
			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Error("HTTP shutdown", "err", err)
				_ = srv.Close()
			}
		}()
	}
	wg.Go(func() {
		if err := watch.Run(ctx, root, func(msg any) { p.Send(msg) }); err != nil {
			p.Send(watcher.Error{Err: err})
		}
	})
	_, err = p.Run()
	select {
	case serverErr := <-failures:
		return fmt.Errorf("HTTP server: %w", serverErr)
	default:
	}
	if err != nil && ctx.Err() == nil {
		return fmt.Errorf("terminal UI: %w", err)
	}
	return nil
}

func createStarter(path, root string) error {
	var language string
	var choices []huh.Option[string]
	configPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return err
	}
	languages := []struct{ label, id string }{{"C++", "cpp"}, {"Rust", "rust"}, {"Python", "python"}, {"OCaml", "ocaml"}}
	if configPath == filepath.Join(root, "eitri.yml") {
		for _, l := range languages {
			choices = append(choices, huh.NewOption(l.label+" · runnable workspace", "init-"+l.id))
		}
	}
	for _, l := range languages {
		choices = append(choices, huh.NewOption(l.label+" · advanced YAML only", l.id))
	}
	err = huh.NewSelect[string]().Title("Pick a starter language configuration.").Options(choices...).Value(&language).Run()
	if err != nil {
		return fmt.Errorf("select language: %w", err)
	}
	if lang, ok := strings.CutPrefix(language, "init-"); ok {
		return initWorkspace(root, lang)
	}
	data, err := templates.FS.ReadFile(language + ".yml")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("create config: %w", err)
	}
	_, writeErr := f.Write(data)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	fmt.Printf("Created %s. Edit it for your workspace, then run eitri again.\n", path)
	return nil
}

// Only live Companion sessions bind a port. Deliver messages through one queue
// so a POST /tests following a problem cannot overtake it.
func newServer(ctx context.Context, addr string, submissions *server.Submissions, p *tea.Program, wg *sync.WaitGroup) *http.Server {
	intake := make(chan tea.Msg, 16)
	wg.Go(func() {
		for {
			select {
			case <-ctx.Done():
				return
			case info := <-intake:
				p.Send(info)
			}
		}
	})
	enqueue := func(requestCtx context.Context, msg tea.Msg) error {
		deliveryCtx, stop := context.WithTimeout(requestCtx, 5*time.Second)
		defer stop()
		select {
		case intake <- msg:
			return nil
		case <-deliveryCtx.Done():
			return deliveryCtx.Err()
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return server.New(addr, func(ctx context.Context, info core.Info) error {
		return enqueue(ctx, info)
	}, func(requestCtx context.Context, test core.Test) error {
		reply := make(chan error, 1)
		if err := enqueue(requestCtx, tui.AddTestCaseRequest{Context: requestCtx, Test: test, Reply: reply}); err != nil {
			return err
		}
		select {
		case err := <-reply:
			return err
		case <-requestCtx.Done():
			return requestCtx.Err()
		case <-ctx.Done():
			return ctx.Err()
		}
	}, submissions)
}
