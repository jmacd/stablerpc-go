package toolkit

import (
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

// WrapCompositeLiteral finds composite literals of a qualified type
// (e.g., stats.Begin) and wraps them in a constructor call while renaming
// the type. Handles both &pkg.Type{...} and pkg.Type{...} forms.
//
// For example, with pkgName="stats", oldType="Begin", newType="BeginEvent",
// constructor="NewBegin":
//
//	&stats.Begin{Client: true}  →  stats.NewBegin(&stats.BeginEvent{Client: true})
//	stats.Begin{Client: true}   →  stats.NewBegin(stats.BeginEvent{Client: true})
//
// Returns the number of literals wrapped.
func WrapCompositeLiteral(gf *GoFile, pkgName, oldType, newType, constructor string) int {
	count := 0
	astutil.Apply(gf.AST, func(cursor *astutil.Cursor) bool {
		// Case 1: &pkg.Type{...} — UnaryExpr wrapping CompositeLit
		if unary, ok := cursor.Node().(*ast.UnaryExpr); ok && unary.Op == token.AND {
			cl, ok := unary.X.(*ast.CompositeLit)
			if !ok {
				return true
			}
			if !isQualifiedType(cl.Type, pkgName, oldType) {
				return true
			}

			// Don't wrap if already wrapped.
			if isAlreadyWrapped(cursor, pkgName, constructor) {
				return false
			}

			// Rename the type in the composite literal.
			renameSelector(cl.Type, newType)

			// Wrap: pkg.Constructor(&pkg.NewType{...})
			wrapped := &ast.CallExpr{
				Fun: &ast.SelectorExpr{
					X:   ast.NewIdent(pkgName),
					Sel: ast.NewIdent(constructor),
				},
				Args: []ast.Expr{unary},
			}
			cursor.Replace(wrapped)
			count++
			return false
		}

		// Case 2: pkg.Type{...} — bare CompositeLit (no &)
		cl, ok := cursor.Node().(*ast.CompositeLit)
		if !ok {
			return true
		}
		if !isQualifiedType(cl.Type, pkgName, oldType) {
			return true
		}
		// Skip if parent is already a UnaryExpr (handled above).
		if _, parentIsUnary := cursor.Parent().(*ast.UnaryExpr); parentIsUnary {
			return true
		}
		// Don't wrap if already wrapped.
		if isAlreadyWrapped(cursor, pkgName, constructor) {
			return false
		}

		renameSelector(cl.Type, newType)

		wrapped := &ast.CallExpr{
			Fun: &ast.SelectorExpr{
				X:   ast.NewIdent(pkgName),
				Sel: ast.NewIdent(constructor),
			},
			Args: []ast.Expr{cl},
		}
		cursor.Replace(wrapped)
		count++
		return false
	}, nil)

	if count > 0 {
		gf.MarkDirty()
	}
	return count
}

// WrapCompositeLiteralUnqualified wraps unqualified composite literals
// (same-package usage). E.g., Begin{...} → NewBegin(&BeginEvent{...}).
func WrapCompositeLiteralUnqualified(gf *GoFile, oldType, newType, constructor string) int {
	count := 0
	astutil.Apply(gf.AST, func(cursor *astutil.Cursor) bool {
		if unary, ok := cursor.Node().(*ast.UnaryExpr); ok && unary.Op == token.AND {
			cl, ok := unary.X.(*ast.CompositeLit)
			if !ok {
				return true
			}
			ident, ok := cl.Type.(*ast.Ident)
			if !ok || ident.Name != oldType {
				return true
			}
			if isAlreadyWrappedUnqualified(cursor, constructor) {
				return false
			}
			ident.Name = newType
			wrapped := &ast.CallExpr{
				Fun:  ast.NewIdent(constructor),
				Args: []ast.Expr{unary},
			}
			cursor.Replace(wrapped)
			count++
			return false
		}

		cl, ok := cursor.Node().(*ast.CompositeLit)
		if !ok {
			return true
		}
		ident, ok := cl.Type.(*ast.Ident)
		if !ok || ident.Name != oldType {
			return true
		}
		if _, parentIsUnary := cursor.Parent().(*ast.UnaryExpr); parentIsUnary {
			return true
		}
		if isAlreadyWrappedUnqualified(cursor, constructor) {
			return false
		}
		ident.Name = newType
		wrapped := &ast.CallExpr{
			Fun:  ast.NewIdent(constructor),
			Args: []ast.Expr{cl},
		}
		cursor.Replace(wrapped)
		count++
		return false
	}, nil)

	if count > 0 {
		gf.MarkDirty()
	}
	return count
}

// WrapCompositeLiteralInDir applies WrapCompositeLiteral to all .go files
// in a directory. If recursive is true, it walks subdirectories too.
func WrapCompositeLiteralInDir(dir, pkgName, oldType, newType, constructor string, recursive bool) (int, error) {
	total := 0

	walkFn := func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if !recursive && path != dir {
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

		n := WrapCompositeLiteral(gf, pkgName, oldType, newType, constructor)
		if n > 0 {
			if err := gf.WriteFile(); err != nil {
				return err
			}
			total += n
		}
		return nil
	}

	if err := filepath.Walk(dir, walkFn); err != nil {
		return total, err
	}
	return total, nil
}

// isQualifiedType checks if an AST expression is pkg.TypeName.
func isQualifiedType(expr ast.Expr, pkgName, typeName string) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return pkg.Name == pkgName && sel.Sel.Name == typeName
}

// renameSelector renames the Sel part of a SelectorExpr.
func renameSelector(expr ast.Expr, newName string) {
	if sel, ok := expr.(*ast.SelectorExpr); ok {
		sel.Sel.Name = newName
	}
}

// isAlreadyWrapped checks if the current node is already wrapped in a
// constructor call (to avoid double-wrapping).
func isAlreadyWrapped(cursor *astutil.Cursor, pkgName, constructor string) bool {
	parent, ok := cursor.Parent().(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := parent.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return pkg.Name == pkgName && sel.Sel.Name == constructor
}

// isAlreadyWrappedUnqualified checks for unqualified constructor wrapping.
func isAlreadyWrappedUnqualified(cursor *astutil.Cursor, constructor string) bool {
	parent, ok := cursor.Parent().(*ast.CallExpr)
	if !ok {
		return false
	}
	ident, ok := parent.Fun.(*ast.Ident)
	if !ok {
		return false
	}
	return ident.Name == constructor
}
