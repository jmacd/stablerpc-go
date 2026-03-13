package toolkit

import (
	"fmt"
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

// StructToSealedInterface converts a struct type declaration to an unexported
// implementation struct, preparing for a sealed interface pattern. This handles
// the struct-side transformation; the interface definition is injected from a
// patch file.
//
// Operations performed:
//  1. Rename the struct declaration (e.g., ServiceConfig → serviceConfigImpl)
//  2. Rename specified exported fields to unexported equivalents
//  3. Rename all identifier references in the same file
//
// Cross-file operations (pointer removal, field-to-method rewrites) are
// handled by separate functions called by the runner.
func StructToSealedInterface(gf *GoFile, structName, implName string, fieldRenames map[string]string) error {
	_, st := FindStruct(gf, structName)
	if st == nil {
		return fmt.Errorf("struct %q not found", structName)
	}

	// Rename the struct declaration.
	if err := RenameDecl(gf, structName, implName); err != nil {
		return fmt.Errorf("rename struct: %w", err)
	}

	// Only rename composite literal usages (ServiceConfig{...} → serviceConfigImpl{...}).
	// Function signatures, variable types etc. should stay as the interface name.
	renameCompositeLitType(gf, structName, implName)

	// Rename specified fields in the struct declaration only.
	// Cross-file field access rewrites are handled by text-fixups.
	for oldField, newField := range fieldRenames {
		renameStructField(st, oldField, newField)
	}

	gf.MarkDirty()
	return nil
}

// renameCompositeLitType renames the type in composite literals from oldName to newName.
// E.g., ServiceConfig{LB: x} → serviceConfigImpl{lbPolicy: x}
func renameCompositeLitType(gf *GoFile, oldName, newName string) {
	ast.Inspect(gf.AST, func(n ast.Node) bool {
		cl, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		if ident, ok := cl.Type.(*ast.Ident); ok && ident.Name == oldName {
			ident.Name = newName
		}
		return true
	})
}

// RemovePointerToType replaces all *TypeName with TypeName throughout the
// file's AST. This is used after converting a struct to an interface, since
// pointer-to-interface (*ServiceConfig) should become just the interface
// (ServiceConfig).
//
// Returns the number of replacements made.
func RemovePointerToType(gf *GoFile, typeName string) int {
	count := 0
	astutil.Apply(gf.AST, func(cursor *astutil.Cursor) bool {
		star, ok := cursor.Node().(*ast.StarExpr)
		if !ok {
			return true
		}
		ident, ok := star.X.(*ast.Ident)
		if !ok || ident.Name != typeName {
			return true
		}
		cursor.Replace(ident)
		count++
		return true
	}, nil)
	if count > 0 {
		gf.MarkDirty()
	}
	return count
}

// RemoveAddressOfVar replaces &varName with varName throughout the file's AST.
// This is used after converting a struct to an interface, since taking the
// address of an interface value is incorrect.
//
// Returns the number of replacements made.
func RemoveAddressOfVar(gf *GoFile, varName string) int {
	count := 0
	astutil.Apply(gf.AST, func(cursor *astutil.Cursor) bool {
		unary, ok := cursor.Node().(*ast.UnaryExpr)
		if !ok || unary.Op != token.AND {
			return true
		}
		ident, ok := unary.X.(*ast.Ident)
		if !ok || ident.Name != varName {
			return true
		}
		cursor.Replace(ident)
		count++
		return true
	}, nil)
	if count > 0 {
		gf.MarkDirty()
	}
	return count
}

// FieldAccessToMethodCall rewrites field access patterns to method call
// patterns using text replacement. This handles patterns like:
//
//	.Methods[ → .Methods()[
//	len(x.Methods) → len(x.Methods())
//	.LB → .LBPolicy()
//
// This operates on the raw file text rather than AST because field access
// to method call conversion in AST is complex and error-prone. The patterns
// are specified as fieldName→methodCall pairs.
//
// Returns the number of files modified.
func FieldAccessToMethodCallInDir(dir string, rewrites map[string]string) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}

	modified := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := string(data)
		changed := false
		for field, method := range rewrites {
			// .Field[ → .Method()[
			old := "." + field + "["
			new := "." + method + "["
			if strings.Contains(text, old) {
				text = strings.ReplaceAll(text, old, new)
				changed = true
			}
			// .Field) → .Method()) (for len(x.Field) patterns)
			old = "." + field + ")"
			new = "." + method + ")"
			if strings.Contains(text, old) {
				text = strings.ReplaceAll(text, old, new)
				changed = true
			}
			// .Field alone at word boundary (for simple access)
			old = "." + field
			new = "." + method
			// Only do this if method ends with () to avoid double-replacement
			if strings.HasSuffix(method, "()") && !strings.HasSuffix(field, "()") {
				// Use more targeted replacement to avoid collisions
				re := regexp.MustCompile(`\.` + regexp.QuoteMeta(field) + `\b`)
				if re.MatchString(text) {
					text = re.ReplaceAllString(text, "."+method)
					changed = true
				}
			}
		}
		if changed {
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				return modified, err
			}
			modified++
		}
	}
	return modified, nil
}

// RemovePointerToTypeInDir removes *TypeName → TypeName in all .go files
// in the directory using text replacement. More reliable than AST for
// cross-file bulk operations.
func RemovePointerToTypeInDir(dir, typeName string) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}

	modified := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := string(data)
		old := "*" + typeName
		if !strings.Contains(text, old) {
			continue
		}
		text = strings.ReplaceAll(text, old, typeName)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return modified, err
		}
		modified++
	}
	return modified, nil
}

// RemoveAddressOfInDir removes &varName → varName using word-boundary-aware
// regex in all .go files in specified files.
func RemoveAddressOfInDir(dir string, varName string, files []string) (int, error) {
	re := regexp.MustCompile(`&` + regexp.QuoteMeta(varName) + `\b`)
	modified := 0
	for _, fname := range files {
		path := filepath.Join(dir, fname)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := string(data)
		if !re.MatchString(text) {
			continue
		}
		text = re.ReplaceAllString(text, varName)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return modified, err
		}
		modified++
	}
	return modified, nil
}

// RenameStructLiteralInDir renames struct literal construction across files.
// E.g., ServiceConfig{...} → serviceConfigImpl{...}
func RenameStructLiteralInDir(dir, oldName, newName string) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}

	modified := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := string(data)
		old := oldName + "{"
		if !strings.Contains(text, old) {
			continue
		}
		text = strings.ReplaceAll(text, old, newName+"{")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return modified, err
		}
		modified++
	}
	return modified, nil
}

// AddTypeAssertionForPrivateFields rewrites varName.privateField to
// varName.(*implName).privateField in specified files. This is needed when
// code accesses private fields on what is now an interface value.
func AddTypeAssertionForPrivateFields(dir, implName string, varNames, privateFields, files []string) (int, error) {
	modified := 0
	for _, fname := range files {
		path := filepath.Join(dir, fname)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := string(data)
		changed := false
		for _, varName := range varNames {
			for _, field := range privateFields {
				old := varName + "." + field
				new := varName + ".(*" + implName + ")." + field
				// Avoid replacing already-asserted patterns.
				if strings.Contains(text, new) {
					continue
				}
				if strings.Contains(text, old) {
					// Use line-by-line replacement to avoid matching substrings
					// like "ac.cc.healthCheckConfig" when varName is "cc".
					lines := strings.Split(text, "\n")
					for i, line := range lines {
						// Simple approach: replace varName.field but not X.varName.field
						idx := 0
						for {
							pos := strings.Index(line[idx:], old)
							if pos < 0 {
								break
							}
							absPos := idx + pos
							// Check the character before varName — if it's a dot or word char, skip.
							if absPos > 0 {
								prev := line[absPos-1]
								if prev == '.' || (prev >= 'a' && prev <= 'z') || (prev >= 'A' && prev <= 'Z') || (prev >= '0' && prev <= '9') || prev == '_' {
									idx = absPos + len(old)
									continue
								}
							}
							// Replace this occurrence.
							line = line[:absPos] + new + line[absPos+len(old):]
							idx = absPos + len(new)
							changed = true
						}
						lines[i] = line
					}
					text = strings.Join(lines, "\n")
				}
			}
		}
		if changed {
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				return modified, err
			}
			modified++
		}
	}
	return modified, nil
}

// renameStructField renames a field within a struct's field list.
func renameStructField(st *ast.StructType, oldName, newName string) {
	for _, field := range st.Fields.List {
		for _, name := range field.Names {
			if name.Name == oldName {
				name.Name = newName
			}
		}
	}
}
