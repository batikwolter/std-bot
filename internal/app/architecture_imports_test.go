package app

import (
	"go/build"
	"strings"
	"testing"
)

// App contains use cases, workflows, and policies. It must not depend on
// adapters or platform packages. This keeps business logic independent of
// infrastructure concerns like databases, queues, or HTTP handlers.

func TestAppDoesNotImportAdapters(t *testing.T) {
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
				t.Fatalf("app imports adapter: %s", imp)
			}
		}
	}
}

func TestAppDoesNotImportPlatform(t *testing.T) {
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
				t.Fatalf("app imports platform: %s", imp)
			}
		}
	}
}
