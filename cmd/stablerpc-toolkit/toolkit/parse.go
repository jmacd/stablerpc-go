package toolkit

import (
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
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
// Uses a two-pass approach: first print to bytes, then format. This
// handles AST modifications that create positional conflicts.
func (gf *GoFile) WriteFile() error {
	if !gf.Dirty {
		return nil
	}

	// First pass: print AST to bytes using printer (tolerant of bad positions).
	var buf strings.Builder
	cfg := &printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 8}
	if err := cfg.Fprint(&buf, gf.Fset, gf.AST); err != nil {
		// If printer fails, try with a fresh FileSet as last resort.
		buf.Reset()
		freshFset := token.NewFileSet()
		if err2 := cfg.Fprint(&buf, freshFset, gf.AST); err2 != nil {
			return err // return original error
		}
	}

	// Second pass: format the printed output (equivalent to gofmt).
	formatted, err := format.Source([]byte(buf.String()))
	if err != nil {
		// If format.Source fails, write the unformatted output.
		// This can happen with ASTs that have complex modifications.
		formatted = []byte(buf.String())
	}

	f, err := os.Create(gf.Path)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(formatted); err != nil {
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
