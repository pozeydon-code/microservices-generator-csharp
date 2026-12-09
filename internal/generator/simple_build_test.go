package generator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/pozeydon-code/microservices-generator-csharp/internal/spec"
)

func TestGeneratedSimpleSolutionsBuild(t *testing.T) {
	dotnet := locateDotnet(t)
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
