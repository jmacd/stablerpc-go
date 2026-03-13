package toolkit

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

// FuncTypeToInterface converts a function type declaration to an interface
// with an adapter pattern. For example:
//
//	type DialOption func(*dialOptions)
//
// becomes:
//
//	type DialOption interface { apply(*dialOptions) }
//	type EmptyDialOption struct{}
//	func (EmptyDialOption) apply(*dialOptions) {}
//	type funcDialOption struct { f func(*dialOptions) }
//	func (fdo *funcDialOption) apply(do *dialOptions) { fdo.f(do) }
//	func newFuncDialOption(f func(*dialOptions)) *funcDialOption { ... }
//
// Parameters:
//   - typeName: the exported type name (e.g., "DialOption")
//   - paramType: the parameter type string (e.g., "*dialOptions")
//   - methodName: the interface method name (e.g., "apply")
//   - adapterName: the adapter struct name (e.g., "funcDialOption")
//   - constructorName: the constructor func name (e.g., "newFuncDialOption")
//   - emptyName: the empty struct name (e.g., "EmptyDialOption")
func FuncTypeToInterface(gf *GoFile, typeName, paramType, methodName, adapterName, constructorName, emptyName string) error {
	ts, ft := FindFuncType(gf, typeName)
	if ts == nil || ft == nil {
		return fmt.Errorf("func type %q not found", typeName)
	}

	// Build the parameter AST node from the string.
	paramExpr := parseTypeExpr(paramType)
	paramName := paramVarName(paramType)

	// Replace the func type with an interface.
	ts.Type = &ast.InterfaceType{
		Methods: &ast.FieldList{
			List: []*ast.Field{
				{
					Names: []*ast.Ident{ast.NewIdent(methodName)},
					Type: &ast.FuncType{
						Params: &ast.FieldList{
							List: []*ast.Field{
								{Type: paramExpr},
							},
						},
					},
				},
			},
		},
	}

	// Add supporting declarations after the type decl.
	newDecls := []ast.Decl{
		// type EmptyDialOption struct{}
		// func (EmptyDialOption) apply(*dialOptions) {}
		makeEmptyStruct(emptyName),
		makeEmptyMethod(emptyName, methodName, paramType),

		// type funcDialOption struct { f func(*dialOptions) }
		makeAdapterStruct(adapterName, ft),

		// func (fdo *funcDialOption) apply(do *dialOptions) { fdo.f(do) }
		makeAdapterMethod(adapterName, methodName, paramName, paramExpr),

		// func newFuncDialOption(f func(*dialOptions)) *funcDialOption { return &funcDialOption{f: f} }
		makeConstructor(constructorName, adapterName, ft),
	}

	// Find the position of the original type decl and insert after it.
	var result []ast.Decl
	for _, decl := range gf.AST.Decls {
		result = append(result, decl)
		if gd, ok := decl.(*ast.GenDecl); ok {
			for _, spec := range gd.Specs {
				if spec == ts {
					result = append(result, newDecls...)
				}
			}
		}
	}
	gf.AST.Decls = result
	gf.MarkDirty()
	return nil
}

// WrapFuncLiterals finds all function literals whose signature matches the
// given parameter type and wraps them with a constructor call. For example:
//
//	func(o *dialOptions) { ... }
//
// becomes:
//
//	newFuncDialOption(func(o *dialOptions) { ... })
//
// Returns the number of literals wrapped.
func WrapFuncLiterals(gf *GoFile, paramType, constructorName string) int {
	count := 0
	astutil.Apply(gf.AST, func(cursor *astutil.Cursor) bool {
		fl, ok := cursor.Node().(*ast.FuncLit)
		if !ok {
			return true
		}
		if !funcLitMatchesParam(fl, paramType) {
			return true
		}

		// Don't wrap if already wrapped (parent is a CallExpr calling constructor).
		if parent, ok := cursor.Parent().(*ast.CallExpr); ok {
			if ident, ok := parent.Fun.(*ast.Ident); ok && ident.Name == constructorName {
				return false
			}
		}

		// Wrap: constructorName(func(o *paramType) { ... })
		wrapped := &ast.CallExpr{
			Fun:  ast.NewIdent(constructorName),
			Args: []ast.Expr{fl},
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

// FixCallSites rewrites direct function-value calls to method calls.
// For example, if DialOption changed from func to interface:
//
//	opt(&cc.dopts) → opt.apply(&cc.dopts)
//
// It finds CallExprs where the function is an Ident matching one of the
// given variable names and the argument matches the pattern, then converts
// to a method call.
func FixCallSites(gf *GoFile, paramType, methodName string, varNames []string) int {
	nameSet := make(map[string]bool)
	for _, n := range varNames {
		nameSet[n] = true
	}

	count := 0
	astutil.Apply(gf.AST, func(cursor *astutil.Cursor) bool {
		call, ok := cursor.Node().(*ast.CallExpr)
		if !ok {
			return true
		}
		ident, ok := call.Fun.(*ast.Ident)
		if !ok || !nameSet[ident.Name] {
			return true
		}

		// Convert ident(args) → ident.method(args)
		call.Fun = &ast.SelectorExpr{
			X:   ast.NewIdent(ident.Name),
			Sel: ast.NewIdent(methodName),
		}
		count++
		return true
	}, nil)
	if count > 0 {
		gf.MarkDirty()
	}
	return count
}

// funcLitMatchesParam checks if a FuncLit's parameter type matches the
// given type string (e.g., "*dialOptions").
func funcLitMatchesParam(fl *ast.FuncLit, paramType string) bool {
	if fl.Type == nil || fl.Type.Params == nil {
		return false
	}
	params := fl.Type.Params.List
	if len(params) != 1 {
		return false
	}
	return typeExprMatchesString(params[0].Type, paramType)
}

// typeExprMatchesString checks if an AST type expression matches a type string.
func typeExprMatchesString(expr ast.Expr, s string) bool {
	if strings.HasPrefix(s, "*") {
		star, ok := expr.(*ast.StarExpr)
		if !ok {
			return false
		}
		return typeExprMatchesString(star.X, s[1:])
	}
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name == s
	}
	return false
}

// parseTypeExpr converts a simple type string to an AST expression.
func parseTypeExpr(s string) ast.Expr {
	if strings.HasPrefix(s, "*") {
		return &ast.StarExpr{X: parseTypeExpr(s[1:])}
	}
	return ast.NewIdent(s)
}

// paramVarName extracts a reasonable parameter variable name from a type.
func paramVarName(paramType string) string {
	name := strings.TrimPrefix(paramType, "*")
	if len(name) > 0 && isUpper(name[0]) {
		return string(toLower(name[0])) + name[1:]
	}
	if len(name) > 0 {
		return name // already lowercase
	}
	return "p"
}

// makeEmptyStruct creates: type EmptyX struct{}
func makeEmptyStruct(name string) ast.Decl {
	return &ast.GenDecl{
		Tok: token.TYPE,
		Specs: []ast.Spec{
			&ast.TypeSpec{
				Name: ast.NewIdent(name),
				Type: &ast.StructType{
					Fields: &ast.FieldList{},
				},
			},
		},
	}
}

// makeEmptyMethod creates: func (EmptyX) method(*paramType) {}
func makeEmptyMethod(structName, methodName, paramType string) ast.Decl {
	return &ast.FuncDecl{
		Recv: &ast.FieldList{
			List: []*ast.Field{
				{Type: ast.NewIdent(structName)},
			},
		},
		Name: ast.NewIdent(methodName),
		Type: &ast.FuncType{
			Params: &ast.FieldList{
				List: []*ast.Field{
					{Type: parseTypeExpr(paramType)},
				},
			},
		},
		Body: &ast.BlockStmt{},
	}
}

// makeAdapterStruct creates: type funcDialOption struct { f func(*dialOptions) }
func makeAdapterStruct(name string, origFuncType *ast.FuncType) ast.Decl {
	return &ast.GenDecl{
		Tok: token.TYPE,
		Specs: []ast.Spec{
			&ast.TypeSpec{
				Name: ast.NewIdent(name),
				Type: &ast.StructType{
					Fields: &ast.FieldList{
						List: []*ast.Field{
							{
								Names: []*ast.Ident{ast.NewIdent("f")},
								Type:  &ast.FuncType{Params: origFuncType.Params},
							},
						},
					},
				},
			},
		},
	}
}

// makeAdapterMethod creates:
//
//	func (fdo *funcDialOption) apply(do *dialOptions) { fdo.f(do) }
func makeAdapterMethod(adapterName, methodName, paramName string, paramExpr ast.Expr) ast.Decl {
	return &ast.FuncDecl{
		Recv: &ast.FieldList{
			List: []*ast.Field{
				{
					Names: []*ast.Ident{ast.NewIdent("fdo")},
					Type:  &ast.StarExpr{X: ast.NewIdent(adapterName)},
				},
			},
		},
		Name: ast.NewIdent(methodName),
		Type: &ast.FuncType{
			Params: &ast.FieldList{
				List: []*ast.Field{
					{
						Names: []*ast.Ident{ast.NewIdent(paramName)},
						Type:  paramExpr,
					},
				},
			},
		},
		Body: &ast.BlockStmt{
			List: []ast.Stmt{
				&ast.ExprStmt{
					X: &ast.CallExpr{
						Fun: &ast.SelectorExpr{
							X:   ast.NewIdent("fdo"),
							Sel: ast.NewIdent("f"),
						},
						Args: []ast.Expr{ast.NewIdent(paramName)},
					},
				},
			},
		},
	}
}

// makeConstructor creates:
//
//	func newFuncDialOption(f func(*dialOptions)) *funcDialOption {
//	    return &funcDialOption{f: f}
//	}
func makeConstructor(constructorName, adapterName string, origFuncType *ast.FuncType) ast.Decl {
	return &ast.FuncDecl{
		Name: ast.NewIdent(constructorName),
		Type: &ast.FuncType{
			Params: &ast.FieldList{
				List: []*ast.Field{
					{
						Names: []*ast.Ident{ast.NewIdent("f")},
						Type:  &ast.FuncType{Params: origFuncType.Params},
					},
				},
			},
			Results: &ast.FieldList{
				List: []*ast.Field{
					{Type: &ast.StarExpr{X: ast.NewIdent(adapterName)}},
				},
			},
		},
		Body: &ast.BlockStmt{
			List: []ast.Stmt{
				&ast.ReturnStmt{
					Results: []ast.Expr{
						&ast.UnaryExpr{
							Op: token.AND,
							X: &ast.CompositeLit{
								Type: ast.NewIdent(adapterName),
								Elts: []ast.Expr{
									&ast.KeyValueExpr{
										Key:   ast.NewIdent("f"),
										Value: ast.NewIdent("f"),
									},
								},
							},
						},
					},
				},
			},
		},
	}
}
