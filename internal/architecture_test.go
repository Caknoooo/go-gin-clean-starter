package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var corePackages = []string{"github.com/google/uuid"}

func moduleRoot(t *testing.T) string {
	t.Helper()
	content, err := os.ReadFile("../go.mod")
	require.NoError(t, err)
	line, _, _ := strings.Cut(string(content), "\n")
	return strings.TrimSpace(strings.TrimPrefix(line, "module "))
}

func violation(pkg, imported string) string {
	from := strings.Split(pkg, "/")
	isInternal := strings.HasPrefix(imported, "internal/")
	isStandard := !isInternal && !strings.Contains(strings.Split(imported, "/")[0], ".")

	switch from[0] {
	case "shared":
		if !isStandard && !slices.Contains(corePackages, imported) && !strings.HasPrefix(imported, "internal/shared/") {
			return "shared code may only use the standard library"
		}
	case "platform":
		if isInternal && !strings.HasPrefix(imported, "internal/platform/") && !strings.HasPrefix(imported, "internal/shared/") {
			return "platform must not know about modules or the app"
		}
	case "modules":
		return moduleViolation(from, imported, isInternal, isStandard)
	}
	return ""
}

func moduleViolation(from []string, imported string, isInternal, isStandard bool) string {
	own := path.Join("internal/modules", from[1])
	isOwn := imported == own || strings.HasPrefix(imported, own+"/")
	isForeignContract := false
	if strings.HasPrefix(imported, "internal/modules/") && !isOwn {
		parts := strings.Split(imported, "/")
		if isForeignContract = len(parts) == 4 && parts[3] == "contract"; !isForeignContract {
			return "modules may only reach each other through contract packages"
		}
	}
	if isInternal && strings.HasPrefix(imported, "internal/app") {
		return "modules must not know about the app"
	}
	if len(from) < 3 {
		return ""
	}

	allowed := map[string][]string{
		"domain":      {},
		"contract":    {},
		"application": {own + "/domain", own + "/contract"},
	}
	layers, isCore := allowed[from[2]]
	if !isCore {
		return ""
	}
	switch {
	case isStandard, slices.Contains(corePackages, imported), strings.HasPrefix(imported, "internal/shared/"):
		return ""
	case slices.Contains(layers, imported), from[2] == "application" && isForeignContract:
		return ""
	}
	return from[2] + " must not depend on " + imported
}

func TestDependenciesPointInward(t *testing.T) {
	root := moduleRoot(t)
	checked := 0
	err := filepath.WalkDir(".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return err
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range parsed.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			imported = strings.TrimPrefix(imported, root+"/")
			assert.Empty(t, violation(filepath.ToSlash(filepath.Dir(file)), imported), "%s imports %s", file, imported)
			checked++
		}
		return nil
	})
	require.NoError(t, err)
	assert.NotZero(t, checked)
}

func TestArchitectureRulesCatchViolations(t *testing.T) {
	for _, tc := range []struct {
		pkg, imported string
		allowed       bool
	}{
		{"modules/user/domain", "gorm.io/gorm", false},
		{"modules/user/domain", "internal/modules/user/application", false},
		{"modules/user/application", "github.com/gin-gonic/gin", false},
		{"modules/user/application", "internal/platform/postgres", false},
		{"modules/user/application", "internal/modules/user/adapter/postgres", false},
		{"modules/auth/application", "internal/modules/user/domain", false},
		{"modules/auth/adapter/http", "internal/modules/user/application", false},
		{"modules/auth", "internal/modules/user", false},
		{"modules/auth/adapter/http", "internal/app", false},
		{"platform/httpx", "internal/modules/user/domain", false},
		{"shared/fault", "github.com/gin-gonic/gin", false},
		{"modules/auth/application", "internal/modules/user/contract", true},
		{"modules/user/application", "internal/modules/user/domain", true},
		{"modules/user/domain", "github.com/google/uuid", true},
		{"modules/user/adapter/postgres", "gorm.io/gorm", true},
		{"app", "internal/modules/user/adapter/postgres", true},
	} {
		assert.Equal(t, tc.allowed, violation(tc.pkg, tc.imported) == "", "%s -> %s", tc.pkg, tc.imported)
	}
}
