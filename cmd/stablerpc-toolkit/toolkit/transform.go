package toolkit

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

// SealInterface adds an unexported method to an interface declaration,
// making it impossible for external packages to implement. Also adds
// no-op implementations of the seal method to all structs in the file
// that have a method matching implMarkerMethod (e.g., "RecvMsg").
func SealInterface(gf *GoFile, interfaceName, sealMethod, implMarkerMethod string) error {
	_, iface := FindInterface(gf, interfaceName)
	if iface == nil {
		return fmt.Errorf("interface %q not found", interfaceName)
	}

	// Check if already sealed.
	for _, field := range iface.Methods.List {
		for _, name := range field.Names {
			if name.Name == sealMethod {
				return nil // already sealed
			}
		}
	}

	// Add the unexported method to the interface.
	iface.Methods.List = append(iface.Methods.List, &ast.Field{
		Names: []*ast.Ident{ast.NewIdent(sealMethod)},
		Type: &ast.FuncType{
			Params: &ast.FieldList{},
		},
	})

	// Find all structs that implement the marker method and add the seal method.
	if implMarkerMethod != "" {
		implTypes := findMethodReceivers(gf, implMarkerMethod)
		for _, typeName := range implTypes {
			if FindMethodDecl(gf, typeName, sealMethod) != nil {
				continue // already has it
			}
			addNoOpMethod(gf, typeName, sealMethod)
		}
	}

	gf.MarkDirty()
	return nil
}

// AddField adds a field to a struct. The field is appended at the end.
// fieldType is the Go source for the type (e.g., "func(context.Context, string) (net.Conn, error)").
// If requiredImport is non-empty, it's added to the file's imports.
func AddField(gf *GoFile, structName, fieldName, fieldType, requiredImport string) error {
	_, st := FindStruct(gf, structName)
	if st == nil {
		return fmt.Errorf("struct %q not found", structName)
	}

	// Check if field already exists.
	for _, field := range st.Fields.List {
		for _, name := range field.Names {
			if name.Name == fieldName {
				return nil // already exists
			}
		}
	}

	st.Fields.List = append(st.Fields.List, &ast.Field{
		Names: []*ast.Ident{ast.NewIdent(fieldName)},
		Type:  ast.NewIdent(fieldType),
	})

	if requiredImport != "" {
		astutil.AddImport(gf.Fset, gf.AST, requiredImport)
	}

	gf.MarkDirty()
	return nil
}

// RenameDecl renames a top-level declaration (type, func, const, var).
// This performs a simple rename of the declaration itself — it does NOT
// rename references throughout the file. Use RenameIdent for that.
func RenameDecl(gf *GoFile, oldName, newName string) error {
	for _, decl := range gf.AST.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name.Name == oldName {
						s.Name.Name = newName
						gf.MarkDirty()
						return nil
					}
				case *ast.ValueSpec:
					for _, name := range s.Names {
						if name.Name == oldName {
							name.Name = newName
							gf.MarkDirty()
							return nil
						}
					}
				}
			}
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name.Name == oldName {
				d.Name.Name = newName
				gf.MarkDirty()
				return nil
			}
		}
	}
	return fmt.Errorf("declaration %q not found", oldName)
}

// RenameIdent renames all occurrences of an identifier throughout the
// file's AST. This is a blunt instrument — use with care.
func RenameIdent(gf *GoFile, oldName, newName string) int {
	count := 0
	ast.Inspect(gf.AST, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && ident.Name == oldName {
			ident.Name = newName
			count++
		}
		return true
	})
	if count > 0 {
		gf.MarkDirty()
	}
	return count
}

// UnexportSymbol renames an exported symbol to its unexported equivalent
// throughout the file. E.g., "ChannelzMetric" → "channelzMetric".
func UnexportSymbol(gf *GoFile, name string) int {
	if len(name) == 0 || !isUpper(name[0]) {
		return 0
	}
	unexported := string(toLower(name[0])) + name[1:]
	return RenameIdent(gf, name, unexported)
}

// RewriteImports replaces all occurrences of oldPath with newPath in
// import declarations. Also rewrites any string literals in the file
// that contain the old path (for go:generate directives, etc.).
func RewriteImports(gf *GoFile, oldPath, newPath string) error {
	changed := false
	for _, imp := range gf.AST.Imports {
		if imp.Path != nil && strings.Trim(imp.Path.Value, `"`) == oldPath {
			imp.Path.Value = `"` + newPath + `"`
			changed = true
		}
		// Also handle subpackage imports.
		path := strings.Trim(imp.Path.Value, `"`)
		if strings.HasPrefix(path, oldPath+"/") {
			newImport := newPath + path[len(oldPath):]
			imp.Path.Value = `"` + newImport + `"`
			changed = true
		}
	}
	if changed {
		gf.MarkDirty()
	}
	return nil
}

// findMethodReceivers returns all receiver type names that have a method
// with the given name in this file.
func findMethodReceivers(gf *GoFile, methodName string) []string {
	seen := make(map[string]bool)
	var types []string
	for _, decl := range gf.AST.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv == nil || fd.Name.Name != methodName {
			continue
		}
		name := recvTypeName(fd)
		if name != "" && !seen[name] {
			seen[name] = true
			types = append(types, name)
		}
	}
	return types
}

// addNoOpMethod adds a no-op method `func (x *typeName) methodName() {}`
// to the file's declarations.
func addNoOpMethod(gf *GoFile, typeName, methodName string) {
	fd := &ast.FuncDecl{
		Recv: &ast.FieldList{
			List: []*ast.Field{
				{
					Names: []*ast.Ident{ast.NewIdent("x")},
					Type:  &ast.StarExpr{X: ast.NewIdent(typeName)},
				},
			},
		},
		Name: ast.NewIdent(methodName),
		Type: &ast.FuncType{
			Params: &ast.FieldList{},
		},
		Body: &ast.BlockStmt{},
	}
	gf.AST.Decls = append(gf.AST.Decls, fd)
}

// RemoveFunc removes a top-level function declaration by name.
// Returns nil if removed or if not found (idempotent).
func RemoveFunc(gf *GoFile, name string) error {
	for i, decl := range gf.AST.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv != nil || fd.Name.Name != name {
			continue
		}
		gf.AST.Decls = append(gf.AST.Decls[:i], gf.AST.Decls[i+1:]...)
		gf.MarkDirty()
		return nil
	}
	return nil
}

// RemoveMethod removes a method declaration by receiver type and method name.
// Returns nil if removed or if not found (idempotent).
func RemoveMethod(gf *GoFile, receiverType, methodName string) error {
	for i, decl := range gf.AST.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv == nil {
			continue
		}
		if fd.Name.Name == methodName && recvTypeName(fd) == receiverType {
			gf.AST.Decls = append(gf.AST.Decls[:i], gf.AST.Decls[i+1:]...)
			gf.MarkDirty()
			return nil
		}
	}
	return nil
}

// RemoveTypeDecl removes a type declaration by name.
// If in a group, removes just that spec; if standalone, removes the whole decl.
// Returns nil if removed or if not found (idempotent).
func RemoveTypeDecl(gf *GoFile, name string) error {
	for i, decl := range gf.AST.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for j, spec := range gd.Specs {
			ts := spec.(*ast.TypeSpec)
			if ts.Name.Name != name {
				continue
			}
			if len(gd.Specs) == 1 {
				gf.AST.Decls = append(gf.AST.Decls[:i], gf.AST.Decls[i+1:]...)
			} else {
				gd.Specs = append(gd.Specs[:j], gd.Specs[j+1:]...)
			}
			gf.MarkDirty()
			return nil
		}
	}
	return nil
}

func isUpper(b byte) bool { return b >= 'A' && b <= 'Z' }
func toLower(b byte) byte { return b + ('a' - 'A') }
