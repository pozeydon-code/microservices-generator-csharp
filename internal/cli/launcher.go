package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/pozeydon-code/microservices-generator-csharp/internal/application"
	"github.com/pozeydon-code/microservices-generator-csharp/internal/tui"
	"golang.org/x/term"
)

var isStartupTerminal = term.IsTerminal
var runLauncherProgram = tui.RunLauncher

// RunTerminal is the process entry point. Explicit commands and redirected
// streams keep the non-interactive CLI contract.
func RunTerminal(args []string, stdin, stdout *os.File, stderr io.Writer) int {
	if len(args) != 0 || !isStartupTerminal(int(stdin.Fd())) || !isStartupTerminal(int(stdout.Fd())) {
		return Run(args, stdout, stderr)
	}
	service, err := application.DefaultService()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	var plan application.GenerationPlan
	var request application.GenerateRequest
	accepted, err := runLauncherProgram(func(selection tui.LaunchSelection) error {
		next := application.GenerateRequest{
			ConfigPath:         strings.TrimSpace(selection.ConfigPath),
			OutputDir:          strings.TrimSpace(selection.OutputDir),
			ConfigBootstrapped: selection.Create,
		}
		prepared, err := prepareProject(service, next)
		if err != nil {
			return err
		}
		plan, request = prepared, next
		return nil
	})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	if !accepted {
		return ExitOK
	}
	return openWorkspace(service, plan, request, stderr)
}

func prepareProject(service application.Service, request application.GenerateRequest) (application.GenerationPlan, error) {
	if request.ConfigPath == "" {
		return application.GenerationPlan{}, errors.New("config path is required")
	}
	if request.OutputDir == "" {
		return application.GenerationPlan{}, errors.New("output directory is required")
	}
	if request.ConfigBootstrapped {
		return service.CreateStarterProject(request)
	}
	info, err := os.Stat(request.ConfigPath)
	if err != nil {
		return application.GenerationPlan{}, fmt.Errorf("read config: %w", err)
	}
	if !info.Mode().IsRegular() {
		return application.GenerationPlan{}, errors.New("config path must point to a regular file")
	}
	return service.PlanGeneration(request)
}
