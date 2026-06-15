package transport

import (
	"go/build"
	"strings"
	"testing"
)

// Transport defines canonical inbound/outbound contracts. It must not depend
// on adapters, app, or platform packages. Violations break the anti-corruption
// boundary that keeps provider DTOs at the adapter edge.

func TestTransportDoesNotImportAdapters(t *testing.T) {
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
				t.Fatalf("transport imports adapter: %s", imp)
			}
		}
	}
}

func TestTransportDoesNotImportApp(t *testing.T) {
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
				t.Fatalf("transport imports app: %s", imp)
			}
		}
	}
}

func TestTransportDoesNotImportPlatform(t *testing.T) {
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
				t.Fatalf("transport imports platform: %s", imp)
			}
		}
	}
}
