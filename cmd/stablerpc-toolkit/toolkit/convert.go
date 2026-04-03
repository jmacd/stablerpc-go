package toolkit

import (
	"fmt"
	"go/ast"
	"go/token"
)

// ConstToVar converts a const declaration to a var declaration.
// Finds the const by name and changes the GenDecl token from CONST to VAR.
// If the const is in a group with other consts, it extracts it into a
// standalone var declaration.
func ConstToVar(gf *GoFile, name string) error {
	gd, vs := FindConstDecl(gf, name)
	if gd == nil {
		return fmt.Errorf("const %q not found", name)
	}

	if len(gd.Specs) == 1 {
		// Standalone const — just change the token.
		gd.Tok = token.VAR
	} else {
		// In a const group — extract this spec and add as standalone var.
		var remaining []ast.Spec
		for _, s := range gd.Specs {
			if s != vs {
				remaining = append(remaining, s)
			}
		}
		gd.Specs = remaining

		newDecl := &ast.GenDecl{
			Tok:   token.VAR,
			Specs: []ast.Spec{vs},
		}
		gf.AST.Decls = append(gf.AST.Decls, newDecl)
	}

	gf.MarkDirty()
	return nil
}

// ConstToFunc converts a const declaration like `const Version = "1.0.0"`
// into a function `func Version() string { return "1.0.0" }`.
// The returnType parameter specifies the return type (e.g., "string").
func ConstToFunc(gf *GoFile, name, returnType string) error {
	gd, vs := FindConstDecl(gf, name)
	if gd == nil {
		return fmt.Errorf("const %q not found", name)
	}
	if len(vs.Values) == 0 {
		return fmt.Errorf("const %q has no value", name)
	}

	// Build the function declaration.
	funcDecl := &ast.FuncDecl{
		Name: ast.NewIdent(name),
		Type: &ast.FuncType{
			Results: &ast.FieldList{
				List: []*ast.Field{
					{Type: ast.NewIdent(returnType)},
				},
			},
		},
		Body: &ast.BlockStmt{
			List: []ast.Stmt{
				&ast.ReturnStmt{
					Results: vs.Values,
				},
			},
		},
	}

	// Remove from const group or remove entire const decl.
	if len(gd.Specs) == 1 {
		// Replace the GenDecl with the FuncDecl.
		for i, decl := range gf.AST.Decls {
			if decl == gd {
				gf.AST.Decls[i] = funcDecl
				break
			}
		}
	} else {
		// Remove this spec from the group, add func separately.
		var remaining []ast.Spec
		for _, s := range gd.Specs {
			if s != vs {
				remaining = append(remaining, s)
			}
		}
		gd.Specs = remaining
		gf.AST.Decls = append(gf.AST.Decls, funcDecl)
	}

	gf.MarkDirty()
	return nil
}

// RetainConst ensures a const with the given name exists in the file.
// If it doesn't exist, adds it with the given value expression.
// This is used to keep backward-compatible constants that upstream removed.
func RetainConst(gf *GoFile, name string, value ast.Expr) error {
	if gd, _ := FindConstDecl(gf, name); gd != nil {
		return nil // already exists
	}

	newDecl := &ast.GenDecl{
		Tok: token.CONST,
		Specs: []ast.Spec{
			&ast.ValueSpec{
				Names:  []*ast.Ident{ast.NewIdent(name)},
				Values: []ast.Expr{value},
			},
		},
	}
	gf.AST.Decls = append(gf.AST.Decls, newDecl)
	gf.MarkDirty()
	return nil
}
