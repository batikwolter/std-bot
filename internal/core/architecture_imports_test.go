package core

import (
	"go/build"
	"strings"
	"testing"
)

// Core is the innermost layer. It must not depend on adapters, app, transport,
// or platform packages. Violations indicate a broken dependency direction.

func TestCoreDoesNotImportAdapters(t *testing.T) {
	pkg, err := build.Default.Import(".", ".", 0)
	if err != nil {
		t.Fatalf("load package: %v", err)
	}
	forbidden := []string{
		"internal/adapters/",
	}
	for _, imp := range pkg.Imports {
		for _, prefix := range forbidden {
			if imp == strings.TrimSuffix(prefix, "/") || strings.HasPrefix(imp, prefix) {
				t.Fatalf("core imports adapter: %s", imp)
			}
		}
	}
}

func TestCoreDoesNotImportApp(t *testing.T) {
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
				t.Fatalf("core imports app: %s", imp)
			}
		}
	}
}

func TestCoreDoesNotImportTransport(t *testing.T) {
	pkg, err := build.Default.Import(".", ".", 0)
	if err != nil {
		t.Fatalf("load package: %v", err)
	}
	forbidden := []string{
		"internal/transport/",
	}
	for _, imp := range pkg.Imports {
		for _, prefix := range forbidden {
			if imp == strings.TrimSuffix(prefix, "/") || strings.HasPrefix(imp, prefix) {
				t.Fatalf("core imports transport: %s", imp)
			}
		}
	}
}

func TestCoreDoesNotImportPlatform(t *testing.T) {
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
				t.Fatalf("core imports platform: %s", imp)
			}
		}
	}
}
