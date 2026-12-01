package core_test

import (
	"errors"
	"go/build"
	"go/token"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const corePath = "ardoise/apps/backend/internal/core/"

type rule struct {
	internal []string
	external []string
	denyStd  []string
}

// rules maps a layer to what its non-test files may import. Adapter families
// (infrastructure/<family>) may import domain, application, and themselves only.
var rules = map[string]rule{
	"domain": {
		external: []string{"ardoise/libs/shared/money"},
		denyStd:  []string{"database/sql", "net/http", "os"},
	},
	"application": {
		internal: []string{"domain"},
		external: []string{"ardoise/libs/shared/money", "github.com/google/uuid", "golang.org/x/crypto/bcrypt"},
		denyStd:  []string{"database/sql", "net/http", "os"},
	},
	"mocks": {
		internal: []string{"domain", "application"},
	},
	"adapter": {
		internal: []string{"domain", "application"},
		external: []string{"*"},
	},
}

func layerOf(importPath string) string {
	rel, ok := strings.CutPrefix(importPath, corePath)
	if !ok {
		return ""
	}
	parts := strings.Split(rel, "/")
	if parts[0] == "infrastructure" && len(parts) > 1 {
		return "adapter:" + parts[1]
	}
	return parts[0]
}

func isStd(path string) bool {
	return !strings.Contains(strings.Split(path, "/")[0], ".") && !strings.HasPrefix(path, "ardoise/")
}

func check(t *testing.T, from string, imports map[string][]token.Position, tests bool) {
	r := rules[strings.Split(from, ":")[0]]
	for _, imp := range slices.Sorted(maps.Keys(imports)) {
		pos := imports[imp]
		to := layerOf(imp)
		var why string
		switch {
		case to != "":
			if to == from || slices.Contains(r.internal, to) {
				continue
			}
			if tests && (to == "mocks" || strings.HasPrefix(from, "adapter:")) {
				continue
			}
			why = from + " may import only " + strings.Join(append([]string{"itself"}, r.internal...), ", ")
		case isStd(imp):
			if !slices.Contains(r.denyStd, imp) {
				continue
			}
			why = from + " must not import " + strings.Join(r.denyStd, ", ")
		default:
			if tests || slices.Contains(r.external, "*") || slices.ContainsFunc(r.external, func(p string) bool { return imp == p || strings.HasPrefix(imp, p+"/") }) {
				continue
			}
			why = from + " may import only these modules: " + strings.Join(r.external, ", ")
		}
		t.Errorf("%s imports %s: %s", pos[0], imp, why)
	}
}

func TestArchitecture(t *testing.T) {
	seen := 0
	err := filepath.WalkDir(".", func(dir string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || dir == "." {
			return err
		}
		pkg, err := build.ImportDir(dir, 0)
		var noGo *build.NoGoError
		if errors.As(err, &noGo) {
			return nil
		}
		if err != nil {
			return err
		}
		from := layerOf(corePath + filepath.ToSlash(dir))
		if _, ok := rules[strings.Split(from, ":")[0]]; !ok {
			t.Errorf("%s: package is in no layer; add it to rules in arch_test.go", dir)
			return nil
		}
		seen++
		check(t, from, pkg.ImportPos, false)
		check(t, from, pkg.TestImportPos, true)
		check(t, from, pkg.XTestImportPos, true)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen == 0 {
		t.Fatal("no packages checked")
	}
}
