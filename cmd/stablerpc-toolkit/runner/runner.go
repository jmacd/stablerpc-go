package runner

import (
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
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
	default:
		return fmt.Errorf("unknown action: %s", step.Action)
	}
}

func (r *Runner) doSealInterface(step *Step) error {
	file := filepath.Join(r.Dir, step.Target.File)
	gf, err := toolkit.ParseFile(file)
	if err != nil {
		return err
	}

	// Evaluate condition if present.
	if step.Condition != "" {
		// For now, we support the common condition: "ClientStream embeds Stream"
		// More conditions can be added as needed.
		if strings.Contains(step.Condition, "embeds") {
			parts := strings.Fields(step.Condition)
			// Find "X embeds Y" or "X still embeds Y"
			var parent, child string
			for i, p := range parts {
				if p == "embeds" && i > 0 && i < len(parts)-1 {
					parent = parts[i-1]
					child = parts[i+1]
					break
				}
			}
			if parent != "" && child != "" {
				if !toolkit.HasEmbedded(gf, parent, child) {
					r.log("  condition not met: %s does not embed %s, skipping", parent, child)
					return nil
				}
			}
		}
	}

	if err := toolkit.SealInterface(gf, step.Target.Interface, step.SealMethod, step.Marker); err != nil {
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

// Placeholder for complex transforms — these will be implemented as
// the toolkit grows.
func (r *Runner) doStructToSealedInterface(step *Step) error {
	r.log("  TODO: struct-to-sealed-interface is not yet implemented in the runner")
	return fmt.Errorf("struct-to-sealed-interface not yet implemented")
}

func (r *Runner) doFuncTypeToInterface(step *Step) error {
	r.log("  TODO: functype-to-interface is not yet implemented in the runner")
	return fmt.Errorf("functype-to-interface not yet implemented")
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
