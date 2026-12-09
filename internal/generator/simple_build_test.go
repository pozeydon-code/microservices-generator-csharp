package generator

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pozeydon-code/microservices-generator-csharp/internal/spec"
)

func TestGeneratedSimpleSolutionsBuild(t *testing.T) {
	dotnet := locateDotnet(t)

	// Simple-mode solutions target net8.0 and are validated against the .NET 8 SDK
	// used by CI (container mcr.microsoft.com/dotnet/sdk:8.0.412). The .NET 10 SDK
	// aborts with CLR error 0x80131506 when building simple-mode solutions on this
	// platform; skip locally rather than report a failure.
	if out, err := exec.Command(dotnet, "--version").Output(); err == nil {
		version := strings.TrimSpace(string(out))
		if strings.HasPrefix(version, "10.") || strings.HasPrefix(version, "11.") {
			t.Skipf("simple-mode build validation requires .NET 8 SDK; SDK %s aborts locally", version)
		}
	}
	cases := []struct {
		name                string
		example             string
		removeRelationships bool
	}{
		{name: "relationships", example: "relationship-service.json"},
		{name: "no_relationships", example: "relationship-service.json", removeRelationships: true},
		{name: "value_object", example: "simple-mode-test.json"},
		{name: "multiple_value_objects", example: "product-service.json"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join("..", "..", "examples", tc.example))
			if err != nil {
				t.Fatalf("read example: %v", err)
			}
			var cfg spec.Config
			if err := json.Unmarshal(content, &cfg); err != nil {
				t.Fatalf("decode example: %v", err)
			}
			cfg.Generation.Mode = "simple"
			if tc.removeRelationships {
				cfg.Services[0].Relationships = nil
			}
			workspace := generateWorkspace(t, cfg)
			output := runDotnetRuntimeCommand(t, dotnet, workspace, "build", "--disable-build-servers", workspace.solutionPath)
			t.Logf("dotnet build --disable-build-servers %s:\n%s", workspace.solutionPath, output)
		})
	}
}
