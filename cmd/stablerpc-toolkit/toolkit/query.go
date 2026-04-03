package toolkit

import (
	"go/ast"
	"go/format"
	"go/token"
	"strings"
)

// FindInterface finds an interface type declaration by name in the file.
// Returns the TypeSpec and InterfaceType, or nil if not found.
func FindInterface(gf *GoFile, name string) (*ast.TypeSpec, *ast.InterfaceType) {
	for _, decl := range gf.AST.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts := spec.(*ast.TypeSpec)
			if ts.Name.Name == name {
				if iface, ok := ts.Type.(*ast.InterfaceType); ok {
					return ts, iface
				}
			}
		}
	}
	return nil, nil
}

// FindStruct finds a struct type declaration by name in the file.
// Returns the TypeSpec and StructType, or nil if not found.
func FindStruct(gf *GoFile, name string) (*ast.TypeSpec, *ast.StructType) {
	for _, decl := range gf.AST.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts := spec.(*ast.TypeSpec)
			if ts.Name.Name == name {
				if st, ok := ts.Type.(*ast.StructType); ok {
					return ts, st
				}
			}
		}
	}
	return nil, nil
}

// FindFuncDecl finds a top-level function declaration by name.
// For methods, use FindMethodDecl instead.
func FindFuncDecl(gf *GoFile, name string) *ast.FuncDecl {
	for _, decl := range gf.AST.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		if fd.Recv == nil && fd.Name.Name == name {
			return fd
		}
	}
	return nil
}

// FindMethodDecl finds a method declaration by receiver type name and
// method name. The receiverType should be the unqualified struct name
// (without pointer), e.g. "Server" matches both (s *Server) and (s Server).
func FindMethodDecl(gf *GoFile, receiverType, methodName string) *ast.FuncDecl {
	for _, decl := range gf.AST.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv == nil {
			continue
		}
		if fd.Name.Name != methodName {
			continue
		}
		if recvTypeName(fd) == receiverType {
			return fd
		}
	}
	return nil
}

// FindTypeDecl finds any type declaration by name (interface, struct, alias, etc).
func FindTypeDecl(gf *GoFile, name string) *ast.TypeSpec {
	for _, decl := range gf.AST.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts := spec.(*ast.TypeSpec)
			if ts.Name.Name == name {
				return ts
			}
		}
	}
	return nil
}

// FindConstDecl finds a const declaration by name. Returns the ValueSpec
// containing it and the GenDecl it belongs to.
func FindConstDecl(gf *GoFile, name string) (*ast.GenDecl, *ast.ValueSpec) {
	for _, decl := range gf.AST.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs := spec.(*ast.ValueSpec)
			for _, id := range vs.Names {
				if id.Name == name {
					return gd, vs
				}
			}
		}
	}
	return nil, nil
}

// FindVarDecl finds a var declaration by name.
func FindVarDecl(gf *GoFile, name string) (*ast.GenDecl, *ast.ValueSpec) {
	for _, decl := range gf.AST.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs := spec.(*ast.ValueSpec)
			for _, id := range vs.Names {
				if id.Name == name {
					return gd, vs
				}
			}
		}
	}
	return nil, nil
}

// HasStructField checks if a struct has a field with the given name.
func HasStructField(gf *GoFile, structName, fieldName string) bool {
	_, st := FindStruct(gf, structName)
	if st == nil {
		return false
	}
	for _, f := range st.Fields.List {
		for _, id := range f.Names {
			if id.Name == fieldName {
				return true
			}
		}
	}
	return false
}

// HasEmbedded checks if an interface embeds another interface by name.
// Checks for both bare identifiers (e.g., "Stream") and selector
// expressions (e.g., "pkg.Stream").
func HasEmbedded(gf *GoFile, interfaceName, embeddedName string) bool {
	_, iface := FindInterface(gf, interfaceName)
	if iface == nil {
		return false
	}
	for _, field := range iface.Methods.List {
		if len(field.Names) > 0 {
			continue // named method, not embedding
		}
		switch t := field.Type.(type) {
		case *ast.Ident:
			if t.Name == embeddedName {
				return true
			}
		case *ast.SelectorExpr:
			if t.Sel.Name == embeddedName {
				return true
			}
		}
	}
	return false
}

// StructFields returns the field names and type strings of a struct.
type FieldInfo struct {
	Name string // empty for embedded fields
	Type string // source representation of the type
}

func StructFields(gf *GoFile, structName string) []FieldInfo {
	_, st := FindStruct(gf, structName)
	if st == nil {
		return nil
	}
	var fields []FieldInfo
	for _, field := range st.Fields.List {
		typeStr := nodeString(gf.Fset, field.Type)
		if len(field.Names) == 0 {
			fields = append(fields, FieldInfo{Type: typeStr})
		} else {
			for _, name := range field.Names {
				fields = append(fields, FieldInfo{Name: name.Name, Type: typeStr})
			}
		}
	}
	return fields
}

// InterfaceMethods returns the method names defined directly on an interface
// (not embedded interfaces).
func InterfaceMethods(gf *GoFile, interfaceName string) []string {
	_, iface := FindInterface(gf, interfaceName)
	if iface == nil {
		return nil
	}
	var methods []string
	for _, field := range iface.Methods.List {
		for _, name := range field.Names {
			methods = append(methods, name.Name)
		}
	}
	return methods
}

// FindFuncType finds a type declaration that is a function type.
// Returns the TypeSpec and FuncType, or nil if not found or not a func type.
func FindFuncType(gf *GoFile, name string) (*ast.TypeSpec, *ast.FuncType) {
	ts := FindTypeDecl(gf, name)
	if ts == nil {
		return nil, nil
	}
	if ft, ok := ts.Type.(*ast.FuncType); ok {
		return ts, ft
	}
	return nil, nil
}

// recvTypeName extracts the receiver type name from a FuncDecl,
// stripping pointer indirection.
func recvTypeName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return ""
	}
	t := fd.Recv.List[0].Type
	if star, ok := t.(*ast.StarExpr); ok {
		t = star.X
	}
	if ident, ok := t.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

// nodeString returns the source representation of an AST node.
func nodeString(fset *token.FileSet, node ast.Node) string {
	var buf strings.Builder
	if err := format.Node(&buf, fset, node); err != nil {
		return "<error>"
	}
	return buf.String()
}
