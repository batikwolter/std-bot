package adapters

import (
	"go/build"
	"strings"
	"testing"
)

// Adapters implement ports and translate external systems to canonical contracts.
// They may import core (for ports) and transport (for canonical contracts).
// They must not import app or platform packages.

func TestAdaptersDoesNotImportApp(t *testing.T) {
	pkg, err := build.Default.Import(".", ".", 0)
	if err != nil {
		t.Fatalf("load package: %v", err)
	}
	forbidden := []string{
		"internal/app/",
	}
	for _, imp := range pkg.Imports {
		for _, prefix := range forbidden {
			if imp == strings.TrimSuffix(prefix, "/") || strings.HasPrefix(imp, prefix) {
				t.Fatalf("adapters imports app: %s", imp)
			}
		}
	}
}

func TestAdaptersDoesNotImportPlatform(t *testing.T) {
	pkg, err := build.Default.Import(".", ".", 0)
	if err != nil {
		t.Fatalf("load package: %v", err)
	}
	forbidden := []string{
		"internal/platform/",
	}
	for _, imp := range pkg.Imports {
		for _, prefix := range forbidden {
			if imp == strings.TrimSuffix(prefix, "/") || strings.HasPrefix(imp, prefix) {
				t.Fatalf("adapters imports platform: %s", imp)
			}
		}
	}
}
