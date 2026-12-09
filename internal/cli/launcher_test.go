package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/pozeydon-code/microservices-generator-csharp/internal/application"
	"github.com/pozeydon-code/microservices-generator-csharp/internal/tui"
)

const startupUsage = "Usage: microgen version\n       microgen generate --config <path> --output <dir> [--force]\n       microgen tui --config <path> --output <dir> [--force] [--new]\n  --new creates a starter config at --config and refuses to overwrite an existing file.\n  --force applies updates to owned output without overwriting manual edits.\n"

func TestTerminalStartupRouting(t *testing.T) {
	for _, tt := range []struct {
		name          string
		stdin, stdout bool
		args          []string
		code          int
		out, err      string
		launch        bool
	}{
		{name: "redirected stdin", stdout: true, code: 2, err: startupUsage},
		{name: "redirected stdout", stdin: true, code: 2, err: startupUsage},
		{name: "both redirected", code: 2, err: startupUsage},
		{name: "explicit help", stdin: true, stdout: true, args: []string{"--help"}, out: startupUsage},
		{name: "interactive cancellation", stdin: true, stdout: true, launch: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			invoke, output := terminalStartupTest(t, dir, tt.stdin, tt.stdout)
			called := false
			runLauncherProgram = func(_ func(tui.LaunchSelection) error) (bool, error) {
				called = true
				return false, nil
			}
			var stderr bytes.Buffer
			if got := invoke(tt.args, &stderr); got != tt.code || stderr.String() != tt.err || output() != tt.out || called != tt.launch {
				t.Fatalf("startup: code=%d stdout=%q stderr=%q launched=%t", got, output(), stderr.String(), called)
			}
			assertStartupEntries(t, dir, 2) // only the redirected test streams
		})
	}
}

func TestTerminalStartupProject(t *testing.T) {
	for _, create := range []bool{false, true} {
		name := "open"
		if create {
			name = "create"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			invoke, output := terminalStartupTest(t, dir, true, true)
			config, out := filepath.Join(dir, "microgen.json"), filepath.Join(dir, "out")
			if !create {
				if err := os.WriteFile(config, []byte(validJSONConfig), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			launcherReturned, workspaceStarted := false, false
			runLauncherProgram = func(submit func(tui.LaunchSelection) error) (bool, error) {
				defer func() { launcherReturned = true }()
				selection := tui.LaunchSelection{Create: create, ConfigPath: config, OutputDir: out}
				if err := submit(tui.LaunchSelection{Create: create, ConfigPath: " ", OutputDir: out}); err == nil {
					t.Fatal("accepted blank config")
				}
				if err := submit(tui.LaunchSelection{Create: create, ConfigPath: config, OutputDir: " "}); err == nil {
					t.Fatal("accepted blank output")
				}
				if create {
					if err := os.WriteFile(config, []byte("existing"), 0o644); err != nil {
						t.Fatal(err)
					}
					if err := submit(selection); fmt.Sprint(err) != fmt.Sprintf("refusing to create starter config because %s already exists", config) {
						t.Fatalf("existing config: %v", err)
					}
					assertStartupConfig(t, config, "existing")
					selection.ConfigPath = filepath.Join(dir, "starter.json")
					config = selection.ConfigPath
				}
				if !create {
					missingConfig := selection
					missingConfig.ConfigPath = filepath.Join(dir, "missing.json")
					if err := submit(missingConfig); !errors.Is(err, os.ErrNotExist) {
						t.Fatalf("missing config: %v", err)
					}
				}
				invalid := selection
				if err := os.WriteFile(out, []byte("not a directory"), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := submit(invalid); err == nil {
					t.Fatal("accepted invalid output")
				}
				assertStartupConfig(t, out, "not a directory")
				if create {
					if _, err := os.Lstat(config); !os.IsNotExist(err) {
						t.Fatalf("starter before valid submission: %v", err)
					}
					invalid.OutputDir = filepath.Join(config, "nested")
					if err := submit(invalid); err == nil {
						t.Fatal("accepted output nested under starter config file")
					}
					if _, err := os.Lstat(config); !os.IsNotExist(err) {
						t.Fatalf("starter after nested output rejection: %v", err)
					}
				} else {
					assertStartupConfig(t, config, validJSONConfig)
				}
				selection.OutputDir = filepath.Join(dir, "valid-output")
				out = selection.OutputDir
				return true, submit(selection)
			}
			runTUIProgram = func(plan application.GenerationPlan, req application.GenerateRequest, _ tui.PlanFunc, _ tui.GenerateFunc, _ tui.UpdateSettingsFunc, _ tui.UpdateServicesFunc, _ tui.UpdateEntitiesFunc, _ tui.UpdateFieldsFunc, _ tui.UpdateValueObjectsFunc, _ tui.UpdateRelationshipsFunc, _ []string) error {
				workspaceStarted = true
				if !launcherReturned || req.ConfigBootstrapped != create || req.ConfigPath != config || req.OutputDir != out || plan.FileCount == 0 {
					t.Fatalf("handoff: returned=%t request=%+v files=%d", launcherReturned, req, plan.FileCount)
				}
				return nil
			}
			var stderr bytes.Buffer
			if code := invoke(nil, &stderr); code != 0 || output() != "" || stderr.Len() != 0 || !workspaceStarted {
				t.Fatalf("code=%d stdout=%q stderr=%q workspace=%t", code, output(), stderr.String(), workspaceStarted)
			}
			if create {
				if _, err := os.Stat(config); err != nil {
					t.Fatal(err)
				}
				assertStartupEntries(t, dir, 5)
			} else {
				assertStartupConfig(t, config, validJSONConfig)
				assertStartupEntries(t, dir, 4)
			}
			if _, err := os.Lstat(out); !os.IsNotExist(err) {
				t.Fatalf("generated output unexpectedly exists: %v", err)
			}
		})
	}
}

func TestExplicitStarterRefusesDanglingSymlink(t *testing.T) {
	dir := t.TempDir()
	path, target := filepath.Join(dir, "config.json"), filepath.Join(dir, "absent.json")
	if err := os.Symlink(target, path); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	original := runTUIProgram
	t.Cleanup(func() { runTUIProgram = original })
	runTUIProgram = func(application.GenerationPlan, application.GenerateRequest, tui.PlanFunc, tui.GenerateFunc, tui.UpdateSettingsFunc, tui.UpdateServicesFunc, tui.UpdateEntitiesFunc, tui.UpdateFieldsFunc, tui.UpdateValueObjectsFunc, tui.UpdateRelationshipsFunc, []string) error {
		t.Error("workspace started for dangling config symlink")
		return nil
	}
	var stdout, stderr bytes.Buffer
	code := Run([]string{"tui", "--new", "--config", path, "--output", filepath.Join(dir, "out")}, &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || stderr.String() != fmt.Sprintf("refusing to create starter config because %s already exists\n", path) {
		t.Errorf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if got, err := os.Readlink(path); got != target || err != nil {
		t.Errorf("symlink = %q, %v", got, err)
	}
	assertStartupEntries(t, dir, 1)
}

func terminalStartupTest(t *testing.T, dir string, stdinTTY, stdoutTTY bool) (func([]string, *bytes.Buffer) int, func() string) {
	t.Helper()
	stdin, err := os.Create(filepath.Join(dir, "stdin"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stdin.Close() })
	stdout, err := os.Create(filepath.Join(dir, "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stdout.Close() })
	originalTTY, originalLauncher, originalWorkspace := isStartupTerminal, runLauncherProgram, runTUIProgram
	t.Cleanup(func() {
		isStartupTerminal, runLauncherProgram, runTUIProgram = originalTTY, originalLauncher, originalWorkspace
	})
	if stdinTTY || stdoutTTY {
		isStartupTerminal = func(fd int) bool {
			return fd == int(stdin.Fd()) && stdinTTY || fd == int(stdout.Fd()) && stdoutTTY
		}
	}
	return func(args []string, stderr *bytes.Buffer) int { return RunTerminal(args, stdin, stdout, stderr) }, func() string {
		b, err := os.ReadFile(stdout.Name())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
}

func assertStartupEntries(t *testing.T, dir string, want int) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != want {
		t.Fatalf("directory entries: %v (%v), want %d", entries, err, want)
	}
}

func assertStartupConfig(t *testing.T, path, want string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil || string(b) != want {
		t.Fatalf("%s contains %q (%v), want %q", path, b, err, want)
	}
}
