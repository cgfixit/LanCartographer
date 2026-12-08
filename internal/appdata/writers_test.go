package appdata

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// directWriters are the only non-test files that may create, replace or
// rename files with package os. Everything else that persists data goes
// through WriteFile or WriteNewFile, which sync before publishing.
var directWriters = map[string]string{
	"internal/appdata/write.go": "the shared writer",
	"internal/export/export.go": "writes the operator-chosen export path and keeps its Windows ACL",
}

var writeCalls = map[string]bool{
	"Create": true, "CreateTemp": true, "Link": true, "OpenFile": true, "Rename": true, "WriteFile": true,
}

// TestFileWritesUseWriteFile fails when code outside directWriters writes
// files with package os. Hand-rolled temp-file-and-rename writers have
// skipped Sync before (favorites, settings and the name cache).
func TestFileWritesUseWriteFile(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if _, ok := directWriters[rel]; ok {
				return nil
			}
			f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
			if err != nil {
				return err
			}
			if generatorOnly(f) {
				return nil
			}
			osName := importName(f, "os")
			if osName == "" {
				return nil
			}
			ast.Inspect(f, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok || !writeCalls[sel.Sel.Name] {
					return true
				}
				if x, ok := sel.X.(*ast.Ident); ok && x.Name == osName {
					t.Errorf("%s:%d: os.%s writes a file directly; use appdata.WriteFile or appdata.WriteNewFile (temp file, Sync, publish), "+
						"or add the file to directWriters in internal/appdata/writers_test.go with a reason",
						rel, fset.Position(sel.Pos()).Line, sel.Sel.Name)
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// generatorOnly reports a //go:build ignore file, such as a go:generate
// program that writes build outputs rather than app data.
func generatorOnly(f *ast.File) bool {
	for _, group := range f.Comments {
		if group.Pos() >= f.Package {
			break
		}
		for _, c := range group.List {
			if strings.TrimSpace(c.Text) == "//go:build ignore" {
				return true
			}
		}
	}
	return false
}

// importName returns the local name a file uses for path, or "".
func importName(f *ast.File, path string) string {
	for _, imp := range f.Imports {
		if p, err := strconv.Unquote(imp.Path.Value); err == nil && p == path {
			if imp.Name != nil {
				return imp.Name.Name
			}
			return path[strings.LastIndex(path, "/")+1:]
		}
	}
	return ""
}
