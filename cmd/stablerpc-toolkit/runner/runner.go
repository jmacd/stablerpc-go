package runner

import (
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jmacd/stablerpc-go/cmd/stablerpc-toolkit/toolkit"
)

// Runner executes instruction files against a target directory.
type Runner struct {
	Dir     string // target directory containing Go source
	BaseDir string // base directory for resolving patch sources
	Verbose bool
}

// Run executes all steps in an instruction file.
func (r *Runner) Run(inst *InstructionFile) error {
	r.log("transition: %s → %s", inst.Transition.From, inst.Transition.To)
	if inst.Context != "" {
		r.log("context: %s", strings.TrimSpace(inst.Context))
	}

	for i, step := range inst.Steps {
		r.log("[%d/%d] %s: %s", i+1, len(inst.Steps), step.Action, step.Description)
		if err := r.runStep(&step); err != nil {
			return fmt.Errorf("step %d (%s): %w", i+1, step.Action, err)
		}
	}
	return nil
}

func (r *Runner) runStep(step *Step) error {
	// Evaluate global condition before running.
	if step.Condition != "" {
		if !r.evaluateCondition(step.Condition) {
			r.log("  condition not met, skipping: %s", step.Condition)
			return nil
		}
	}

	switch step.Action {
	case "seal-interface":
		return r.doSealInterface(step)
	case "const-to-func":
		return r.doConstToFunc(step)
	case "const-to-var":
		return r.doConstToVar(step)
	case "retain-const":
		return r.doRetainConst(step)
	case "add-field":
		return r.doAddField(step)
	case "inject-file":
		return r.doInjectFile(step)
	case "rewrite-imports":
		return r.doRewriteImports(step)
	case "rename":
		return r.doRename(step)
	case "unexport":
		return r.doUnexport(step)
	case "struct-to-sealed-interface":
		return r.doStructToSealedInterface(step)
	case "functype-to-interface":
		return r.doFuncTypeToInterface(step)
	case "text-fixups":
		return r.doTextFixups(step)
	case "rewrite-value-to-call":
		return r.doRewriteValueToCall(step)
	case "const-to-var-in-file":
		return r.doConstToVarInFile(step)
	case "rename-package-qualifier":
		return r.doRenamePackageQualifier(step)
	case "private-field-assertions":
		return r.doPrivateFieldAssertions(step)
	case "remove-func":
		return r.doRemoveFunc(step)
	case "remove-method":
		return r.doRemoveMethod(step)
	case "remove-type":
		return r.doRemoveType(step)
	case "struct-to-alias":
		return r.doStructToAlias(step)
	case "relocate-type":
		return r.doRelocateType(step)
	case "wrap-composite-literal":
		return r.doWrapCompositeLiteral(step)
	default:
		return fmt.Errorf("unknown action: %s", step.Action)
	}
}

func (r *Runner) doSealInterface(step *Step) error {
	file := filepath.Join(r.Dir, step.Target.File)
	gf, err := toolkit.ParseFile(file)
	if err != nil {
		if step.SkipIfMissing {
			r.log("  file %s not found, skipping", step.Target.File)
			return nil
		}
		return err
	}

	if err := toolkit.SealInterface(gf, step.Target.Interface, step.SealMethod, step.Marker); err != nil {
		if step.SkipIfMissing {
			r.log("  seal-interface skipping: %v", err)
			return nil
		}
		return err
	}
	return gf.WriteFile()
}

func (r *Runner) doConstToFunc(step *Step) error {
	files := r.resolveFiles(step)
	retType := step.ReturnType
	if retType == "" {
		retType = "string"
	}

	for _, fname := range files {
		file := filepath.Join(r.Dir, fname)
		gf, err := toolkit.ParseFile(file)
		if err != nil {
			continue // file may not exist at this version
		}
		if gd, _ := toolkit.FindConstDecl(gf, step.Target.Symbol); gd != nil {
			if err := toolkit.ConstToFunc(gf, step.Target.Symbol, retType); err != nil {
				return err
			}
			if err := gf.WriteFile(); err != nil {
				return err
			}
			r.log("  converted const %s to func in %s", step.Target.Symbol, fname)

			// Apply dependent fixups.
			r.applyFixups(step.DependentFixups)
			return nil
		}
	}
	if step.SkipIfMissing {
		r.log("  const %q not found, skipping (skip_if_missing)", step.Target.Symbol)
		return nil
	}
	return fmt.Errorf("const %q not found in any of %v", step.Target.Symbol, files)
}

func (r *Runner) doConstToVar(step *Step) error {
	files := r.resolveFiles(step)
	for _, fname := range files {
		file := filepath.Join(r.Dir, fname)
		gf, err := toolkit.ParseFile(file)
		if err != nil {
			continue
		}
		if gd, _ := toolkit.FindConstDecl(gf, step.Target.Symbol); gd != nil {
			if err := toolkit.ConstToVar(gf, step.Target.Symbol); err != nil {
				return err
			}
			if err := gf.WriteFile(); err != nil {
				return err
			}
			r.log("  converted const %s to var in %s", step.Target.Symbol, fname)
			return nil
		}
	}
	if step.SkipIfMissing {
		r.log("  const %q not found, skipping (skip_if_missing)", step.Target.Symbol)
		return nil
	}
	return fmt.Errorf("const %q not found in any of %v", step.Target.Symbol, files)
}

func (r *Runner) doRetainConst(step *Step) error {
	files := r.resolveFiles(step)
	for _, fname := range files {
		file := filepath.Join(r.Dir, fname)
		gf, err := toolkit.ParseFile(file)
		if err != nil {
			continue
		}
		// Parse value as an AST expression.
		value := &ast.BasicLit{Kind: 9, Value: step.Value} // token.STRING = 9
		if step.Value == "true" || step.Value == "false" {
			value = nil // use ident
		}
		var expr ast.Expr
		if value != nil {
			expr = value
		} else {
			expr = ast.NewIdent(step.Value)
		}
		if err := toolkit.RetainConst(gf, step.Target.Symbol, expr); err != nil {
			return err
		}
		if err := gf.WriteFile(); err != nil {
			return err
		}
		r.log("  retained const %s in %s", step.Target.Symbol, fname)
		return nil
	}
	return fmt.Errorf("no file found for retain-const in %v", files)
}

func (r *Runner) doAddField(step *Step) error {
	file := filepath.Join(r.Dir, step.Target.File)
	gf, err := toolkit.ParseFile(file)
	if err != nil {
		return err
	}
	if err := toolkit.AddField(gf, step.Target.Struct, step.FieldName, step.FieldType, step.Import); err != nil {
		return err
	}
	return gf.WriteFile()
}

func (r *Runner) doInjectFile(step *Step) error {
	src := step.Source
	if !filepath.IsAbs(src) {
		src = filepath.Join(r.BaseDir, src)
	}
	return toolkit.InjectFile(src, r.Dir, step.ImportRewrites)
}

func (r *Runner) doRewriteImports(step *Step) error {
	files, err := toolkit.ParseDir(r.Dir)
	if err != nil {
		return err
	}
	for _, gf := range files {
		if err := toolkit.RewriteImports(gf, step.From, step.To); err != nil {
			return err
		}
		if err := gf.WriteFile(); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) doRename(step *Step) error {
	files := r.resolveFiles(step)
	for _, fname := range files {
		file := filepath.Join(r.Dir, fname)
		gf, err := toolkit.ParseFile(file)
		if err != nil {
			continue
		}
		toolkit.RenameIdent(gf, step.OldName, step.NewName)
		if err := gf.WriteFile(); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) doUnexport(step *Step) error {
	files := r.resolveFiles(step)
	for _, fname := range files {
		file := filepath.Join(r.Dir, fname)
		gf, err := toolkit.ParseFile(file)
		if err != nil {
			continue
		}
		toolkit.UnexportSymbol(gf, step.Target.Symbol)
		if err := gf.WriteFile(); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) doStructToSealedInterface(step *Step) error {
	// Step 1: Inject the interface definition from the patch source.
	if step.PatchSource != "" {
		src := step.PatchSource
		if !filepath.IsAbs(src) {
			src = filepath.Join(r.BaseDir, src)
		}
		if err := toolkit.InjectFile(src, r.Dir, step.ImportRewrites); err != nil {
			return fmt.Errorf("inject patch: %w", err)
		}
		r.log("  injected %s", step.PatchSource)
	}

	// Step 2: Build field rename map from field_rewrites.
	fieldRenames := make(map[string]string)
	fieldToMethod := make(map[string]string)
	for fieldName, rewrite := range step.FieldRewrites {
		if rewrite.Unexport != "" {
			fieldRenames[fieldName] = rewrite.Unexport
		}
		if rewrite.Method != "" {
			fieldToMethod[fieldName] = rewrite.Method
		}
	}

	// Step 3: Find the struct in the source file or affected files.
	var gf *toolkit.GoFile
	file := filepath.Join(r.Dir, step.Target.File)
	foundInFile := ""

	// Try the primary target file first.
	if primary, err := toolkit.ParseFile(file); err == nil {
		if _, st := toolkit.FindStruct(primary, step.Target.Struct); st != nil {
			gf = primary
			foundInFile = step.Target.File
		}
	}

	// If not found in primary, try affected files.
	if gf == nil {
		for _, alt := range step.AffectedFiles {
			altPath := filepath.Join(r.Dir, alt)
			if f, err := toolkit.ParseFile(altPath); err == nil {
				if _, st := toolkit.FindStruct(f, step.Target.Struct); st != nil {
					gf = f
					file = altPath
					foundInFile = alt
					break
				}
			}
		}
	}

	if gf == nil {
		if step.SkipIfMissing {
			r.log("  struct %q not found, skipping", step.Target.Struct)
			return nil
		}
		return fmt.Errorf("struct %q not found in %s or affected files", step.Target.Struct, step.Target.File)
	}

	if err := toolkit.StructToSealedInterface(gf, step.Target.Struct, step.ImplName, fieldRenames); err != nil {
		return err
	}
	if err := gf.WriteFile(); err != nil {
		return err
	}
	r.log("  renamed struct %s → %s in %s", step.Target.Struct, step.ImplName, foundInFile)

	// Step 4: Remove *StructName → StructName across affected files.
	if _, err := toolkit.RemovePointerToTypeInDir(r.Dir, step.Target.Struct); err != nil {
		return fmt.Errorf("remove pointer-to-type: %w", err)
	}

	// Step 5: Remove &varName → varName for common ServiceConfig variables.
	if _, err := toolkit.RemoveAddressOfInDir(r.Dir, "sc", step.AffectedFiles); err != nil {
		r.log("  warning: remove address-of: %v", err)
	}

	// Step 6: Rewrite field access → method calls.
	if len(fieldToMethod) > 0 {
		if _, err := toolkit.FieldAccessToMethodCallInDir(r.Dir, fieldToMethod); err != nil {
			return fmt.Errorf("field-to-method: %w", err)
		}
	}

	// Step 7: Rename struct literals across all files.
	if _, err := toolkit.RenameStructLiteralInDir(r.Dir, step.Target.Struct, step.ImplName); err != nil {
		return fmt.Errorf("rename struct literal: %w", err)
	}

	r.log("  struct-to-sealed-interface complete for %s", step.Target.Struct)
	return nil
}

func (r *Runner) doFuncTypeToInterface(step *Step) error {
	// Find the file containing the func type declaration.
	files := r.resolveFiles(step)
	var targetFile string
	var gf *toolkit.GoFile
	for _, fname := range files {
		path := filepath.Join(r.Dir, fname)
		f, err := toolkit.ParseFile(path)
		if err != nil {
			continue
		}
		if ts, _ := toolkit.FindFuncType(f, step.Target.Type); ts != nil {
			targetFile = fname
			gf = f
			break
		}
	}
	if gf == nil {
		if step.SkipIfMissing {
			r.log("  func type %q not found, skipping", step.Target.Type)
			return nil
		}
		return fmt.Errorf("func type %q not found in any of %v", step.Target.Type, files)
	}

	// Convert the func type to an interface.
	if err := toolkit.FuncTypeToInterface(
		gf,
		step.Target.Type,
		step.ParamType,
		step.Method,
		step.Adapter,
		step.Constructor,
		step.Empty,
	); err != nil {
		return err
	}

	// Wrap func literals in the same file.
	wrapped := toolkit.WrapFuncLiterals(gf, step.ParamType, step.Constructor)
	r.log("  wrapped %d func literals in %s", wrapped, targetFile)

	if err := gf.WriteFile(); err != nil {
		return err
	}
	r.log("  converted func type %s to interface in %s", step.Target.Type, targetFile)

	// Wrap func literals in all other .go files.
	allFiles, err := toolkit.ParseDir(r.Dir)
	if err != nil {
		return err
	}
	for fname, f := range allFiles {
		if fname == filepath.Base(targetFile) {
			continue
		}
		n := toolkit.WrapFuncLiterals(f, step.ParamType, step.Constructor)
		if n > 0 {
			r.log("  wrapped %d func literals in %s", n, fname)
			if err := f.WriteFile(); err != nil {
				return err
			}
		}
	}

	// Apply call site fixups.
	r.applyFixups(step.CallSiteRewrites)

	r.log("  functype-to-interface complete for %s", step.Target.Type)
	return nil
}

// evaluateCondition parses and evaluates a condition string.
// Supported patterns:
//   - "file_exists <filename>" — checks if file exists in target dir
//   - "file_contains <filename> <pattern>" — checks if file contains text
//   - "not_file_contains <filename> <pattern>" — checks if file does NOT contain text
//   - "<X> embeds <Y>" — checks if interface X embeds Y (requires step.Target.File)
func (r *Runner) evaluateCondition(cond string) bool {
	parts := strings.Fields(cond)
	if len(parts) < 2 {
		return true // unknown format, assume true
	}

	switch parts[0] {
	case "file_exists":
		path := filepath.Join(r.Dir, parts[1])
		_, err := os.Stat(path)
		return err == nil

	case "file_contains":
		if len(parts) < 3 {
			return true
		}
		path := filepath.Join(r.Dir, parts[1])
		data, err := os.ReadFile(path)
		if err != nil {
			return false
		}
		pattern := strings.Join(parts[2:], " ")
		pattern = strings.Trim(pattern, "'\"")
		return strings.Contains(string(data), pattern)

	case "not_file_contains":
		if len(parts) < 3 {
			return true
		}
		path := filepath.Join(r.Dir, parts[1])
		data, err := os.ReadFile(path)
		if err != nil {
			return true // file doesn't exist = doesn't contain
		}
		pattern := strings.Join(parts[2:], " ")
		pattern = strings.Trim(pattern, "'\"")
		return !strings.Contains(string(data), pattern)

	case "not_struct_field":
		// not_struct_field <file> <struct> <field>
		if len(parts) < 4 {
			return true
		}
		path := filepath.Join(r.Dir, parts[1])
		gf, err := toolkit.ParseFile(path)
		if err != nil {
			return true // file doesn't parse = field absent
		}
		return !toolkit.HasStructField(gf, parts[2], parts[3])

	case "struct_field":
		// struct_field <file> <struct> <field>
		if len(parts) < 4 {
			return true
		}
		path := filepath.Join(r.Dir, parts[1])
		gf, err := toolkit.ParseFile(path)
		if err != nil {
			return false
		}
		return toolkit.HasStructField(gf, parts[2], parts[3])

	default:
		// Check for "X embeds Y" pattern.
		for i, p := range parts {
			if p == "embeds" && i > 0 && i < len(parts)-1 {
				parent := parts[i-1]
				child := parts[i+1]
				// Try to find the file with the interface.
				var fileToCheck string
				// Check for "in <file>" suffix.
				for j := i + 2; j < len(parts)-1; j++ {
					if parts[j] == "in" {
						fileToCheck = parts[j+1]
						break
					}
				}
				if fileToCheck == "" {
					return true // can't check, assume true
				}
				path := filepath.Join(r.Dir, fileToCheck)
				gf, err := toolkit.ParseFile(path)
				if err != nil {
					return false
				}
				return toolkit.HasEmbedded(gf, parent, child)
			}
		}
	}
	return true // unknown condition, assume true
}

func (r *Runner) doTextFixups(step *Step) error {
	for _, fixup := range step.TextFixups {
		files := fixup.Files
		if len(files) == 0 {
			if fixup.Recursive {
				// Walk all .go files recursively.
				err := filepath.Walk(r.Dir, func(path string, info os.FileInfo, err error) error {
					if err != nil {
						return err
					}
					if !info.IsDir() && strings.HasSuffix(info.Name(), ".go") {
						rel, _ := filepath.Rel(r.Dir, path)
						files = append(files, rel)
					}
					return nil
				})
				if err != nil {
					return err
				}
			} else {
				// Apply to .go files in root dir only.
				entries, err := os.ReadDir(r.Dir)
				if err != nil {
					return err
				}
				for _, e := range entries {
					if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
						files = append(files, e.Name())
					}
				}
			}
		}

		var re *regexp.Regexp
		if fixup.Regex {
			var err error
			re, err = regexp.Compile(fixup.Pattern)
			if err != nil {
				return fmt.Errorf("bad regex %q: %w", fixup.Pattern, err)
			}
		}

		for _, fname := range files {
			path := filepath.Join(r.Dir, fname)
			data, err := os.ReadFile(path)
			if err != nil {
				if step.SkipIfMissing || os.IsNotExist(err) {
					continue
				}
				return err
			}
			text := string(data)
			var newText string
			var matched bool
			if fixup.Regex {
				if re.MatchString(text) {
					newText = re.ReplaceAllString(text, fixup.Replace)
					matched = true
				}
			} else {
				if strings.Contains(text, fixup.Pattern) {
					newText = strings.ReplaceAll(text, fixup.Pattern, fixup.Replace)
					matched = true
				}
			}
			if matched {
				if err := os.WriteFile(path, []byte(newText), 0o644); err != nil {
					return err
				}
				r.log("  fixup in %s: %q → %q", fname, fixup.Pattern, fixup.Replace)
			}
		}
	}
	return nil
}

func (r *Runner) doPrivateFieldAssertions(step *Step) error {
	if step.PrivateFieldAssertions == nil {
		return fmt.Errorf("private_field_assertions not specified")
	}
	pfa := step.PrivateFieldAssertions
	_, err := toolkit.AddTypeAssertionForPrivateFields(
		r.Dir,
		pfa.ImplName,
		pfa.VarNames,
		pfa.PrivateFields,
		pfa.Files,
	)
	return err
}

func (r *Runner) doRewriteValueToCall(step *Step) error {
	importPath := step.Target.Symbol // import path to match
	symbol := step.NewName           // symbol name to rewrite
	pkgName := step.PkgName          // Go package name (e.g., "grpc")
	if importPath == "" || symbol == "" || pkgName == "" {
		return fmt.Errorf("rewrite-value-to-call requires target.symbol (import path), new_name (symbol), and pkg_name")
	}
	if step.Recursive {
		n, err := toolkit.RewriteValueToCallRecursive(r.Dir, importPath, pkgName, symbol)
		if err != nil {
			return err
		}
		r.log("  rewrote %d value→call sites for %s.%s (recursive)", n, pkgName, symbol)
	} else {
		n, err := toolkit.RewriteValueToCallInDir(r.Dir, importPath, pkgName, symbol)
		if err != nil {
			return err
		}
		r.log("  rewrote %d value→call sites for %s.%s", n, pkgName, symbol)
	}
	return nil
}

func (r *Runner) doConstToVarInFile(step *Step) error {
	files := r.resolveFiles(step)
	symbol := step.Target.Symbol
	if symbol == "" {
		return fmt.Errorf("const-to-var-in-file requires target.symbol")
	}
	for _, f := range files {
		path := filepath.Join(r.Dir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			if step.SkipIfMissing {
				continue
			}
			return fmt.Errorf("file not found: %s", f)
		}
		if err := toolkit.ConstToVarInFile(path, symbol); err != nil {
			return err
		}
		r.log("  const→var %q in %s", symbol, f)
	}
	return nil
}

func (r *Runner) doRenamePackageQualifier(step *Step) error {
	importPath := step.Target.Symbol
	oldPkg := step.OldName
	newPkg := step.NewName
	if importPath == "" || oldPkg == "" || newPkg == "" {
		return fmt.Errorf("rename-package-qualifier requires target.symbol (import path), old_name, new_name")
	}
	n, err := toolkit.RenamePackageQualifierRecursive(r.Dir, importPath, oldPkg, newPkg)
	if err != nil {
		return err
	}
	r.log("  renamed %d package qualifiers %s→%s (import %s)", n, oldPkg, newPkg, importPath)
	return nil
}

func (r *Runner) doRemoveFunc(step *Step) error {
	files := r.resolveFiles(step)
	symbol := step.Target.Symbol
	if symbol == "" {
		return fmt.Errorf("remove-func requires target.symbol")
	}
	for _, fname := range files {
		path := filepath.Join(r.Dir, fname)
		gf, err := toolkit.ParseFile(path)
		if err != nil {
			if step.SkipIfMissing {
				continue
			}
			return err
		}
		if toolkit.FindFuncDecl(gf, symbol) == nil {
			continue
		}
		if err := toolkit.RemoveFunc(gf, symbol); err != nil {
			return err
		}
		if err := gf.WriteFile(); err != nil {
			return err
		}
		r.log("  removed func %s from %s", symbol, fname)
		return nil
	}
	if step.SkipIfMissing {
		r.log("  func %q not found, skipping", symbol)
		return nil
	}
	return fmt.Errorf("func %q not found in any of %v", symbol, files)
}

func (r *Runner) doRemoveMethod(step *Step) error {
	files := r.resolveFiles(step)
	symbol := step.Target.Symbol
	receiverType := step.Target.Struct
	if symbol == "" || receiverType == "" {
		return fmt.Errorf("remove-method requires target.symbol and target.struct")
	}
	for _, fname := range files {
		path := filepath.Join(r.Dir, fname)
		gf, err := toolkit.ParseFile(path)
		if err != nil {
			if step.SkipIfMissing {
				continue
			}
			return err
		}
		if toolkit.FindMethodDecl(gf, receiverType, symbol) == nil {
			continue
		}
		if err := toolkit.RemoveMethod(gf, receiverType, symbol); err != nil {
			return err
		}
		if err := gf.WriteFile(); err != nil {
			return err
		}
		r.log("  removed method %s.%s from %s", receiverType, symbol, fname)
		return nil
	}
	if step.SkipIfMissing {
		r.log("  method %s.%s not found, skipping", receiverType, symbol)
		return nil
	}
	return fmt.Errorf("method %s.%s not found in any of %v", receiverType, symbol, files)
}

func (r *Runner) doRemoveType(step *Step) error {
	files := r.resolveFiles(step)
	symbol := step.Target.Symbol
	if symbol == "" {
		symbol = step.Target.Type
	}
	if symbol == "" {
		return fmt.Errorf("remove-type requires target.symbol or target.type")
	}
	for _, fname := range files {
		path := filepath.Join(r.Dir, fname)
		gf, err := toolkit.ParseFile(path)
		if err != nil {
			if step.SkipIfMissing {
				continue
			}
			return err
		}
		if toolkit.FindTypeDecl(gf, symbol) == nil {
			continue
		}
		if err := toolkit.RemoveTypeDecl(gf, symbol); err != nil {
			return err
		}
		if err := gf.WriteFile(); err != nil {
			return err
		}
		r.log("  removed type %s from %s", symbol, fname)
		return nil
	}
	if step.SkipIfMissing {
		r.log("  type %q not found, skipping", symbol)
		return nil
	}
	return fmt.Errorf("type %q not found in any of %v", symbol, files)
}

func (r *Runner) doStructToAlias(step *Step) error {
	files := r.resolveFiles(step)
	structName := step.Target.Struct
	if structName == "" {
		structName = step.Target.Type
	}
	if structName == "" {
		return fmt.Errorf("struct-to-alias requires target.struct or target.type")
	}
	targetDir := filepath.Join(r.Dir, step.TargetDir)
	if step.TargetFile == "" || step.TargetPkg == "" || step.ImportPath == "" || step.ImportAlias == "" {
		return fmt.Errorf("struct-to-alias requires target_dir, target_file, target_pkg, import_path, import_alias")
	}

	for _, fname := range files {
		path := filepath.Join(r.Dir, fname)
		gf, err := toolkit.ParseFile(path)
		if err != nil {
			if step.SkipIfMissing {
				continue
			}
			return err
		}
		ts := toolkit.FindTypeDecl(gf, structName)
		if ts == nil {
			continue
		}
		// Skip if already a type alias.
		if ts.Assign.IsValid() {
			r.log("  %s is already a type alias in %s, skipping", structName, fname)
			return nil
		}
		if err := toolkit.StructToAlias(
			gf, structName,
			targetDir, step.TargetFile,
			step.TargetPkg, step.ImportPath, step.ImportAlias,
		); err != nil {
			return err
		}
		if err := gf.WriteFile(); err != nil {
			return err
		}
		r.log("  relocated %s to %s/%s, aliased in %s", structName, step.TargetDir, step.TargetFile, fname)
		return nil
	}
	if step.SkipIfMissing {
		r.log("  struct %q not found, skipping", structName)
		return nil
	}
	return fmt.Errorf("struct %q not found in any of %v", structName, files)
}

// resolveFiles returns the list of target files from a step.
func (r *Runner) resolveFiles(step *Step) []string {
	if step.Target.File != "" {
		return []string{step.Target.File}
	}
	return step.Target.Files
}

// applyFixups applies pattern→replacement fixups across all .go files
// in the target directory using simple string replacement.
func (r *Runner) applyFixups(fixups []Fixup) {
	if len(fixups) == 0 {
		return
	}
	entries, err := os.ReadDir(r.Dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		path := filepath.Join(r.Dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := string(data)
		changed := false
		for _, f := range fixups {
			if strings.Contains(text, f.Pattern) {
				text = strings.ReplaceAll(text, f.Pattern, f.Replace)
				changed = true
				r.log("  fixup in %s: %q → %q", e.Name(), f.Pattern, f.Replace)
			}
		}
		if changed {
			os.WriteFile(path, []byte(text), 0o644)
		}
	}
}

func (r *Runner) log(format string, args ...any) {
	if r.Verbose {
		fmt.Printf(format+"\n", args...)
	}
}

func (r *Runner) doWrapCompositeLiteral(step *Step) error {
	pkgName := step.PkgName
	if pkgName == "" {
		return fmt.Errorf("wrap-composite-literal requires pkg_name")
	}
	if len(step.WrapTypes) == 0 {
		return fmt.Errorf("wrap-composite-literal requires wrap_types")
	}

	recursive := step.Recursive
	for _, wt := range step.WrapTypes {
		if wt.OldName == "" || wt.NewName == "" || wt.Constructor == "" {
			return fmt.Errorf("wrap_types entry requires old_name, new_name, constructor")
		}

		n, err := toolkit.WrapCompositeLiteralInDir(
			r.Dir, pkgName, wt.OldName, wt.NewName, wt.Constructor, recursive,
		)
		if err != nil {
			return fmt.Errorf("wrap %s.%s: %w", pkgName, wt.OldName, err)
		}
		r.log("  wrapped %d %s.%s → %s.%s(%s.%s{...})",
			n, pkgName, wt.OldName, pkgName, wt.Constructor, pkgName, wt.NewName)
	}
	return nil
}

func (r *Runner) doRelocateType(step *Step) error {
	srcFile := step.Target.File
	symbol := step.Target.Symbol
	dstDir := step.TargetDir
	dstPkg := step.TargetPkg
	dstFile := step.TargetFile

	if srcFile == "" || symbol == "" || dstDir == "" || dstPkg == "" || dstFile == "" {
		return fmt.Errorf("relocate-type requires target.file, target.symbol, target_dir, target_pkg, target_file")
	}

	srcPath := filepath.Join(r.Dir, srcFile)
	gf, err := toolkit.ParseFile(srcPath)
	if err != nil {
		if step.SkipIfMissing {
			r.log("  %s not found, skipping", srcFile)
			return nil
		}
		return err
	}

	dstDirAbs := filepath.Join(r.Dir, dstDir)
	renames, err := toolkit.RelocateType(gf, symbol, dstDirAbs, dstPkg, dstFile)
	if err != nil {
		return fmt.Errorf("relocate-type: %w", err)
	}

	r.log("  relocated type %s from %s to %s/%s", symbol, srcFile, dstDir, dstFile)
	for old, new := range renames {
		r.log("    exported field: %s → %s", old, new)
	}

	// Build-tag out the original source file so the forwarding file takes over
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}
	content := string(data)
	if !strings.Contains(content, "//go:build ignore") {
		content = "//go:build ignore\n\n" + content
		if err := os.WriteFile(srcPath, []byte(content), 0o644); err != nil {
			return err
		}
		r.log("  build-tagged out %s", srcFile)
	}

	// Generate forwarding file — in forwarding_dir if specified, else source dir
	fwdDir := filepath.Dir(srcPath)
	fwdPkgName := gf.AST.Name.Name
	if step.ForwardingDir != "" {
		fwdDir = filepath.Join(r.Dir, step.ForwardingDir)
		os.MkdirAll(fwdDir, 0o755)
		// Derive package name from the forwarding dir's existing files or the dir name
		fwdPkgName = filepath.Base(step.ForwardingDir)
	}
	fwdPath := filepath.Join(fwdDir, strings.TrimSuffix(filepath.Base(srcFile), ".go")+"_forwarding.go")

	if err := toolkit.GenerateForwardingFile(gf, symbol, dstPkg, step.ImportPath, fwdPath, fwdPkgName, renames); err != nil {
		return fmt.Errorf("generate forwarding: %w", err)
	}
	r.log("  generated forwarding file: %s", filepath.Base(fwdPath))

	// If forwarding_dir differs from source dir, handle the source dir:
	// Don't build-tag — other code may depend on functions there.
	// Instead, remove the type definition and rewrite field references
	// to use the exported names from the shared package.
	if step.ForwardingDir != "" {
		// Remove the type from source (alias from the shared package covers it)
		if err := toolkit.RemoveTypeDecl(gf, symbol); err != nil {
			r.log("  warning: could not remove type %s from source: %v", symbol, err)
		} else {
			r.log("  removed type %s from %s", symbol, srcFile)
		}
		// Remove associated types too
		assocTypes := toolkit.FindAssociatedTypes(gf, symbol)
		for _, at := range assocTypes {
			toolkit.RemoveTypeDecl(gf, at)
		}
		// Add import for the shared package and type alias
		toolkit.AddImport(gf, "si", step.ImportPath)
		toolkit.AddTypeAlias(gf, symbol, "si", symbol)
		// Rewrite field references
		for _, decl := range gf.AST.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			toolkit.ExportFieldRefs(fd, renames)
		}
		if err := gf.WriteFile(); err != nil {
			return fmt.Errorf("write source: %w", err)
		}
		// Also build-tag out the original status/status.go if it has an alias
		fwdDir := filepath.Join(r.Dir, step.ForwardingDir)
		entries, _ := os.ReadDir(fwdDir)
		for _, e := range entries {
			if e.IsDir() || strings.Contains(e.Name(), "_forwarding.go") {
				continue
			}
			if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			filePath := filepath.Join(fwdDir, e.Name())
			data, _ := os.ReadFile(filePath)
			content := string(data)
			if !strings.Contains(content, "//go:build ignore") {
				content = "//go:build ignore\n\n" + content
				os.WriteFile(filePath, []byte(content), 0o644)
				r.log("  build-tagged out %s", filepath.Join(step.ForwardingDir, e.Name()))
			}
		}
	}

	return nil
}
