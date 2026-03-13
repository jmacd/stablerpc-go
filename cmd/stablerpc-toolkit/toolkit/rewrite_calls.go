package toolkit

import (
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

// RewriteValueToCall finds all references to pkg.Symbol used as a value
// (not already a function call) and wraps them in a call expression.
// This is used after converting a const to a func — callers that
// referenced the const as a value now need to call the function.
//
// For example, after converting `const Version = "1.0"` to
// `func Version() string`, a reference like `grpc.Version` becomes
// `grpc.Version()`.
//
// See https://commandcenter.blogspot.com/2011/08/regular-expressions-in-lexing-and.html
func RewriteValueToCall(gf *GoFile, pkgAlias, symbol string) int {
	count := 0
	astutil.Apply(gf.AST, func(cursor *astutil.Cursor) bool {
		sel, ok := cursor.Node().(*ast.SelectorExpr)
		if !ok {
			return true
		}
		ident, ok := sel.X.(*ast.Ident)
		if !ok || ident.Name != pkgAlias || sel.Sel.Name != symbol {
			return true
		}

		// Check if this SelectorExpr is already the Fun of a CallExpr.
		parent := cursor.Parent()
		if call, ok := parent.(*ast.CallExpr); ok && call.Fun == sel {
			return true // already a call, skip
		}

		// Wrap in a CallExpr: pkg.Symbol → pkg.Symbol()
		cursor.Replace(&ast.CallExpr{
			Fun: sel,
		})
		count++
		return true
	}, nil)
	if count > 0 {
		gf.MarkDirty()
	}
	return count
}

// RewriteValueToCallInDir applies RewriteValueToCall to all .go files
// in a directory (non-recursive) that import the given package path.
// pkgName is the Go package name (e.g., "grpc") which may differ from
// the last element of importPath. Returns total number of rewrites.
func RewriteValueToCallInDir(dir, importPath, pkgName, symbol string) (int, error) {
	files, err := ParseDir(dir)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, gf := range files {
		alias := importAlias(gf, importPath, pkgName)
		if alias == "" {
			continue
		}
		n := RewriteValueToCall(gf, alias, symbol)
		total += n
	}
	return total, WriteAll(files)
}

// RewriteValueToCallRecursive applies RewriteValueToCall to all .go
// files in a directory tree that import the given package path.
// pkgName is the Go package name (e.g., "grpc").
func RewriteValueToCallRecursive(rootDir, importPath, pkgName, symbol string) (int, error) {
	total := 0
	err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			// Skip hidden dirs and vendor.
			name := info.Name()
			if strings.HasPrefix(name, ".") || name == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".go") || strings.HasSuffix(info.Name(), "_test.go") {
			return nil
		}
		gf, err := ParseFile(path)
		if err != nil {
			return nil // skip unparseable files
		}
		alias := importAlias(gf, importPath, pkgName)
		if alias == "" {
			return nil
		}
		n := RewriteValueToCall(gf, alias, symbol)
		if n > 0 {
			if err := gf.WriteFile(); err != nil {
				return err
			}
		}
		total += n
		return nil
	})
	return total, err
}

// importAlias returns the local name used for an import path in a file.
// Returns "" if the file does not import the path. The defaultPkg
// parameter is the package name declared by the imported module (e.g.,
// "grpc" for google.golang.org/grpc), which may differ from the last
// path element.
func importAlias(gf *GoFile, importPath, defaultPkg string) string {
	for _, imp := range gf.AST.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		if path != importPath {
			continue
		}
		if imp.Name != nil && imp.Name.Name != "." && imp.Name.Name != "_" {
			return imp.Name.Name
		}
		return defaultPkg
	}
	return ""
}

// ConstToVarInFile converts a const declaration to var within a specific
// file at a given path. This handles the case where a subpackage uses
// a const block that references a symbol we've changed from const to var.
func ConstToVarInFile(path, constName string) error {
	gf, err := ParseFile(path)
	if err != nil {
		return err
	}
	gd, _ := FindConstDecl(gf, constName)
	if gd == nil {
		return nil // not found, nothing to do
	}
	gd.Tok = token.VAR
	gf.MarkDirty()
	return gf.WriteFile()
}
