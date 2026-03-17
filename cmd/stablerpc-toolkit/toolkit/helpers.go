package toolkit

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/ast/astutil"
)

// AddImport adds a named import to the file.
func AddImport(gf *GoFile, name, path string) {
	astutil.AddNamedImport(gf.Fset, gf.AST, name, path)
	gf.Dirty = true
}

// AddTypeAlias adds `type LocalName = pkg.RemoteName` to the file.
func AddTypeAlias(gf *GoFile, localName, pkgAlias, remoteName string) {
	alias := &ast.GenDecl{
		Tok: token.TYPE,
		Specs: []ast.Spec{
			&ast.TypeSpec{
				Name:   ast.NewIdent(localName),
				Assign: 1, // marks it as an alias (=)
				Type: &ast.SelectorExpr{
					X:   ast.NewIdent(pkgAlias),
					Sel: ast.NewIdent(remoteName),
				},
			},
		},
	}
	gf.AST.Decls = append([]ast.Decl{alias}, gf.AST.Decls...)
	gf.Dirty = true
}

// FindAssociatedTypes returns names of types associated with the given type
// (types that have methods returning *typeName).
func FindAssociatedTypes(gf *GoFile, typeName string) []string {
	assocs := findAssociatedTypes(gf.AST, typeName)
	var names []string
	for _, a := range assocs {
		names = append(names, a.name)
	}
	return names
}
