package toolkit

import (
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// GoFile holds a parsed Go source file and its metadata.
type GoFile struct {
	Path  string
	Fset  *token.FileSet
	AST   *ast.File
	Dirty bool // true if AST was modified and needs writing back
}

// ParseFile parses a single .go file. It uses parser.AllErrors and
// parser.ParseComments so that files with unresolved imports or minor
// errors can still be manipulated. This is essential because the source
// may not compile until after all transforms are applied.
func ParseFile(path string) (*GoFile, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments|parser.AllErrors)
	if err != nil {
		// Even with errors, the parser returns a partial AST.
		// We accept it if we got a file back.
		if f == nil {
			return nil, err
		}
	}
	return &GoFile{
		Path: path,
		Fset: fset,
		AST:  f,
	}, nil
}

// ParseDir parses all .go files in a directory (non-recursive, excluding
// test files). Returns a map of filename → GoFile.
func ParseDir(dir string) (map[string]*GoFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	files := make(map[string]*GoFile)
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(dir, name)
		gf, err := ParseFile(path)
		if err != nil {
			return nil, err
		}
		files[name] = gf
	}
	return files, nil
}

// WriteFile writes the AST back to disk using go/format (gofmt-style).
// Only writes if Dirty is true. Resets Dirty after writing.
func (gf *GoFile) WriteFile() error {
	if !gf.Dirty {
		return nil
	}
	f, err := os.Create(gf.Path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := format.Node(f, gf.Fset, gf.AST); err != nil {
		return err
	}
	gf.Dirty = false
	return nil
}

// WriteAll writes all dirty files in the map back to disk.
func WriteAll(files map[string]*GoFile) error {
	for _, gf := range files {
		if err := gf.WriteFile(); err != nil {
			return err
		}
	}
	return nil
}

// MarkDirty marks the file as needing to be written back.
func (gf *GoFile) MarkDirty() {
	gf.Dirty = true
}
