package toolkit

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

// StructToAlias moves a struct definition from a source file to a target
// internal package file, replacing it with a type alias. This ensures the
// type identity is the internal package's type from the start.
//
// Parameters:
//   - gf: the source GoFile containing the struct
//   - structName: name of the struct to relocate
//   - targetDir: directory for the internal package (e.g., "internal/serviceconfig")
//   - targetFile: filename in targetDir (e.g., "methodconfig.go")
//   - targetPkg: package name for the internal file (e.g., "serviceconfig")
//   - importPath: full import path for the internal package
//   - importAlias: import alias for the source file (e.g., "internalserviceconfig")
//
// If targetDir/targetFile already defines the struct, the function only
// ensures the alias exists in the source file (idempotent).
func StructToAlias(
	gf *GoFile,
	structName string,
	targetDir string,
	targetFile string,
	targetPkg string,
	importPath string,
	importAlias string,
) error {
	// Check if the struct exists in the source file.
	ts := FindTypeDecl(gf, structName)
	if ts == nil {
		return nil // struct doesn't exist (maybe already aliased or missing)
	}

	// Check if it's already an alias (type X = Y).
	if ts.Assign.IsValid() {
		return nil // already a type alias, nothing to do
	}

	// Verify it's a struct type.
	st, ok := ts.Type.(*ast.StructType)
	if !ok {
		return fmt.Errorf("%s is not a struct type", structName)
	}

	// Ensure target directory exists.
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("create target dir: %w", err)
	}

	// Write the struct to the target file (only if it doesn't already
	// define the struct).
	targetPath := filepath.Join(targetDir, targetFile)
	if err := writeStructToPackage(structName, st, targetPkg, targetPath, gf.Fset); err != nil {
		return fmt.Errorf("write struct to %s: %w", targetPath, err)
	}

	// Remove comments that belong to the struct's fields. Without this,
	// the printer interleaves field doc-comments with the alias line
	// because they retain their original positions.
	removeStructFieldComments(gf, st)

	// Replace the struct definition with a type alias in the source file.
	// type MethodConfig = internalserviceconfig.MethodConfig
	ts.Assign = token.Pos(1) // mark as alias (non-zero Assign pos)
	ts.Type = &ast.SelectorExpr{
		X:   ast.NewIdent(importAlias),
		Sel: ast.NewIdent(structName),
	}

	// Add the import for the internal package.
	astutil.AddNamedImport(gf.Fset, gf.AST, importAlias, importPath)

	gf.MarkDirty()
	return nil
}

// writeStructToPackage writes a struct definition to a Go file in the
// target package. Only exported fields are included (unexported fields
// reference types from the original package that may not exist here).
// If the file already exists and contains the struct, this is a no-op.
func writeStructToPackage(
	structName string,
	st *ast.StructType,
	pkgName string,
	filePath string,
	fset *token.FileSet,
) error {
	// If file exists, check if it already has the struct.
	if _, err := os.Stat(filePath); err == nil {
		existing, err := ParseFile(filePath)
		if err == nil {
			if FindTypeDecl(existing, structName) != nil {
				return nil // already defined
			}
		}
		// File exists but doesn't have the struct — append it.
		return appendStructToFile(filePath, structName, st, fset)
	}

	// Build a new struct with only exported fields.
	exportedSt := filterExportedFields(st)

	// File doesn't exist — create it with the struct definition.
	var imports []string
	needsTime := false
	ast.Inspect(exportedSt, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if ident, ok := sel.X.(*ast.Ident); ok && ident.Name == "time" {
				needsTime = true
			}
		}
		return true
	})
	if needsTime {
		imports = append(imports, `"time"`)
	}

	var buf strings.Builder
	fmt.Fprintf(&buf, "package %s\n\n", pkgName)
	if len(imports) > 0 {
		buf.WriteString("import (\n")
		for _, imp := range imports {
			fmt.Fprintf(&buf, "\t%s\n", imp)
		}
		buf.WriteString(")\n\n")
	}

	fmt.Fprintf(&buf, "// %s is relocated here to maintain stable type identity.\n", structName)
	fmt.Fprintf(&buf, "type %s ", structName)

	cfg := &printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 8}
	if err := cfg.Fprint(&buf, fset, exportedSt); err != nil {
		return fmt.Errorf("print struct: %w", err)
	}
	buf.WriteString("\n")

	formatted, err := format.Source([]byte(buf.String()))
	if err != nil {
		formatted = []byte(buf.String())
	}

	return os.WriteFile(filePath, formatted, 0644)
}

// appendStructToFile appends a struct definition to an existing Go file.
func appendStructToFile(
	filePath string,
	structName string,
	st *ast.StructType,
	fset *token.FileSet,
) error {
	gf, err := ParseFile(filePath)
	if err != nil {
		return err
	}

	// Build the type declaration with only exported fields.
	exportedSt := filterExportedFields(st)
	newDecl := &ast.GenDecl{
		Tok: token.TYPE,
		Specs: []ast.Spec{
			&ast.TypeSpec{
				Name: ast.NewIdent(structName),
				Type: exportedSt,
			},
		},
	}
	gf.AST.Decls = append(gf.AST.Decls, newDecl)
	gf.MarkDirty()
	return gf.WriteFile()
}

// filterExportedFields returns a copy of the struct type with only
// exported fields. Unexported fields may reference types from the
// original package that don't exist in the target package.
func filterExportedFields(st *ast.StructType) *ast.StructType {
	var exported []*ast.Field
	for _, field := range st.Fields.List {
		if len(field.Names) == 0 {
			// Embedded field — check if the type name is exported.
			if isExportedType(field.Type) {
				exported = append(exported, field)
			}
			continue
		}
		// Named field — check if the first name is exported.
		if field.Names[0].IsExported() {
			exported = append(exported, field)
		}
	}
	return &ast.StructType{
		Fields: &ast.FieldList{List: exported},
	}
}

// isExportedType checks if an AST type expression represents an exported type.
func isExportedType(expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.IsExported()
	case *ast.StarExpr:
		return isExportedType(t.X)
	case *ast.SelectorExpr:
		return t.Sel.IsExported()
	}
	return false
}

// removeStructFieldComments removes comment groups that fall within a
// struct's field list from the file's comment list. This prevents the
// printer from interleaving field doc-comments with a replacement alias.
func removeStructFieldComments(gf *GoFile, st *ast.StructType) {
	if st.Fields == nil || len(st.Fields.List) == 0 {
		return
	}
	start := st.Fields.Opening
	if !start.IsValid() {
		start = st.Pos()
	}
	end := st.Fields.Closing
	if !end.IsValid() {
		end = st.End()
	}

	var kept []*ast.CommentGroup
	for _, cg := range gf.AST.Comments {
		if cg.Pos() >= start && cg.End() <= end {
			continue // inside the struct — drop it
		}
		kept = append(kept, cg)
	}
	gf.AST.Comments = kept
}
