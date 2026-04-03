package toolkit

import (
	"fmt"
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
//
// Uses a print→reparse→format pipeline to handle AST modifications that
// create positional conflicts (e.g., wrapping nodes with astutil.Apply).
func (gf *GoFile) WriteFile() error {
	if !gf.Dirty {
		return nil
	}

	// Step 1: Print AST using the ORIGINAL FileSet. The original positions
	// keep comment-to-code associations intact. New nodes (position 0) may
	// cause minor formatting issues, but comments stay attached.
	var buf strings.Builder
	cfg := &printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 8}
	if err := cfg.Fprint(&buf, gf.Fset, gf.AST); err != nil {
		return fmt.Errorf("printer.Fprint: %w", err)
	}

	// Step 2: Re-parse the printed output. This gives us a fresh AST with
	// consistent positions (no conflicts from cursor.Replace).
	freshFset := token.NewFileSet()
	reparsed, err := parser.ParseFile(freshFset, gf.Path, buf.String(), parser.ParseComments|parser.AllErrors)
	if err != nil && reparsed == nil {
		return fmt.Errorf("reparse failed: %w", err)
	}

	// Step 3: Format the re-parsed AST.
	var fmtBuf strings.Builder
	if err := format.Node(&fmtBuf, freshFset, reparsed); err != nil {
		// Fallback: just use format.Source on the printed bytes.
		fmtSrc, err2 := format.Source([]byte(buf.String()))
		if err2 != nil {
			fmtSrc = []byte(buf.String())
		}
		return os.WriteFile(gf.Path, fmtSrc, 0644)
	}
	formatted := []byte(fmtBuf.String())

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

// clearPositions sets all token.Pos values in the AST to token.NoPos (0).
// This is necessary after AST manipulations (wrapping, inserting nodes)
// that create positional conflicts which confuse go/printer.
func clearPositions(f *ast.File) {
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		switch x := n.(type) {
		case *ast.Ident:
			x.NamePos = token.NoPos
		case *ast.BasicLit:
			x.ValuePos = token.NoPos
		case *ast.FuncDecl:
			// Keep function declarations positionally ordered.
		case *ast.GenDecl:
			x.TokPos = token.NoPos
			x.Lparen = token.NoPos
			x.Rparen = token.NoPos
		case *ast.BlockStmt:
			x.Lbrace = token.NoPos
			x.Rbrace = token.NoPos
		case *ast.FieldList:
			x.Opening = token.NoPos
			x.Closing = token.NoPos
		case *ast.CallExpr:
			x.Lparen = token.NoPos
			x.Rparen = token.NoPos
			x.Ellipsis = token.NoPos
		case *ast.CompositeLit:
			x.Lbrace = token.NoPos
			x.Rbrace = token.NoPos
		case *ast.ParenExpr:
			x.Lparen = token.NoPos
			x.Rparen = token.NoPos
		case *ast.FuncLit:
			// Covered by BlockStmt and FuncType children.
		case *ast.FuncType:
			x.Func = token.NoPos
		case *ast.IfStmt:
			x.If = token.NoPos
		case *ast.ForStmt:
			x.For = token.NoPos
		case *ast.RangeStmt:
			x.For = token.NoPos
			x.TokPos = token.NoPos
		case *ast.SwitchStmt:
			x.Switch = token.NoPos
		case *ast.TypeSwitchStmt:
			x.Switch = token.NoPos
		case *ast.CaseClause:
			x.Case = token.NoPos
			x.Colon = token.NoPos
		case *ast.ReturnStmt:
			x.Return = token.NoPos
		case *ast.AssignStmt:
			x.TokPos = token.NoPos
		case *ast.BinaryExpr:
			x.OpPos = token.NoPos
		case *ast.UnaryExpr:
			x.OpPos = token.NoPos
		case *ast.StarExpr:
			x.Star = token.NoPos
		case *ast.SelectorExpr:
			// Sel is an Ident, handled above.
		case *ast.IndexExpr:
			x.Lbrack = token.NoPos
			x.Rbrack = token.NoPos
		case *ast.SliceExpr:
			x.Lbrack = token.NoPos
			x.Rbrack = token.NoPos
		case *ast.TypeAssertExpr:
			x.Lparen = token.NoPos
			x.Rparen = token.NoPos
		case *ast.KeyValueExpr:
			x.Colon = token.NoPos
		case *ast.MapType:
			x.Map = token.NoPos
		case *ast.ArrayType:
			x.Lbrack = token.NoPos
		case *ast.StructType:
			x.Struct = token.NoPos
		case *ast.InterfaceType:
			x.Interface = token.NoPos
		case *ast.Ellipsis:
			x.Ellipsis = token.NoPos
		case *ast.ChanType:
			x.Begin = token.NoPos
			x.Arrow = token.NoPos
		case *ast.GoStmt:
			x.Go = token.NoPos
		case *ast.DeferStmt:
			x.Defer = token.NoPos
		case *ast.BranchStmt:
			x.TokPos = token.NoPos
		case *ast.SelectStmt:
			x.Select = token.NoPos
		case *ast.CommClause:
			x.Case = token.NoPos
			x.Colon = token.NoPos
		case *ast.SendStmt:
			x.Arrow = token.NoPos
		case *ast.IncDecStmt:
			x.TokPos = token.NoPos
		case *ast.LabeledStmt:
			x.Colon = token.NoPos
		case *ast.ImportSpec:
			x.EndPos = token.NoPos
		case *ast.ValueSpec:
			// No direct position field to clear.
		case *ast.TypeSpec:
			x.Assign = token.NoPos
		case *ast.File:
			x.Package = token.NoPos
		}
		return true
	})
	// Clear comment positions too.
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			c.Slash = token.NoPos
		}
	}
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
