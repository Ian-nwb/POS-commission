// Package archtest enforces module boundaries: a module may import another module
// only through its contract package.
package archtest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const modulePrefix = "pos/api/modules/"

func TestModulesOnlyImportContracts(t *testing.T) {
	root := filepath.Join("..", "modules")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		owner := e.Name()
		err := filepath.WalkDir(filepath.Join(root, owner), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, imp := range f.Imports {
				p, _ := strconv.Unquote(imp.Path.Value)
				rest, ok := strings.CutPrefix(p, modulePrefix)
				if !ok {
					continue
				}
				target, sub, _ := strings.Cut(rest, "/")
				if target != owner && sub != "contract" {
					t.Errorf("%s imports %s: modules may only import other modules' contract package", path, p)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
