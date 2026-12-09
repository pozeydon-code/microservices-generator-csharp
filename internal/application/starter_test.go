package application

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/pozeydon-code/microservices-generator-csharp/internal/spec"
)

type starterValidatorFunc func(spec.Config) error

func (validate starterValidatorFunc) ValidateConfig(cfg spec.Config) error { return validate(cfg) }

func TestStarterDoesNotReplaceConfigCreatedDuringValidation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "starter.json")
	service := NewService(Ports{ConfigValidator: starterValidatorFunc(func(spec.Config) error {
		return os.WriteFile(path, []byte("concurrent config"), 0o600)
	})})
	_, err := service.CreateStarterConfig(path)
	if fmt.Sprint(err) != fmt.Sprintf("refusing to create starter config because %s already exists", path) {
		t.Errorf("create returned %v", err)
	}
	if got, err := os.ReadFile(path); string(got) != "concurrent config" || err != nil {
		t.Errorf("existing file after create: %q (%v)", got, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Errorf("directory after rejection: %v (%v)", entries, err)
	}
}
