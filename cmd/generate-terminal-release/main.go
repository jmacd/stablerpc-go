// generate-terminal-release generates a grpc-go "terminal release" shim
// module that forwards all exported symbols to go.stablerpc.io/grpc with
// //go:fix inline directives. Running `go fix` on code that imports the
// shim mechanically migrates it to stablerpc-go.
//
// Usage:
//
//	generate-terminal-release -src <stablerpc-dir> -out <output-dir> -pkg <pkg1,pkg2,...>
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/types"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

const (
	stableModule = "go.stablerpc.io/grpc"
	grpcModule   = "google.golang.org/grpc"
)

// subpackages to generate shims for (relative to module root)
var defaultPackages = []string{
	"",                      // root
	"codes",                 // status codes
	"status",                // error status
	"credentials",           // transport credentials
	"credentials/insecure",  // insecure credentials
	"metadata",              // request metadata
	"backoff",               // backoff config
	"encoding",              // codec registration
	"encoding/gzip",         // gzip compressor
}

func main() {
	srcDir := flag.String("src", "", "stablerpc-go source directory (output/ from replay)")
	outDir := flag.String("out", "", "output directory for terminal release")
	pkgList := flag.String("pkg", "", "comma-separated subpackages (default: OTel set)")
	flag.Parse()

	if *srcDir == "" || *outDir == "" {
		flag.Usage()
		os.Exit(1)
	}

	subpkgs := defaultPackages
	if *pkgList != "" {
		subpkgs = strings.Split(*pkgList, ",")
	}

	// Build full import paths
	var stablePaths []string
	for _, sub := range subpkgs {
		if sub == "" {
			stablePaths = append(stablePaths, stableModule)
		} else {
			stablePaths = append(stablePaths, stableModule+"/"+sub)
		}
	}

	// Load packages from stablerpc-go source
	cfg := &packages.Config{
		Mode: packages.NeedTypes | packages.NeedName | packages.NeedSyntax |
			packages.NeedImports | packages.NeedDeps,
		Dir: *srcDir,
	}

	log.Printf("Loading %d packages from %s...", len(stablePaths), *srcDir)
	pkgs, err := packages.Load(cfg, stablePaths...)
	if err != nil {
		log.Fatalf("loading packages: %v", err)
	}

	// Check for load errors (non-fatal, some packages may have build issues)
	for _, pkg := range pkgs {
		for _, e := range pkg.Errors {
			log.Printf("  warning: %s: %v", pkg.PkgPath, e)
		}
	}

	// Generate shims
	for _, pkg := range pkgs {
		if pkg.Types == nil {
			log.Printf("  skipping %s (no type info)", pkg.PkgPath)
			continue
		}
		if err := generateShim(pkg, *outDir); err != nil {
			log.Fatalf("generating shim for %s: %v", pkg.PkgPath, err)
		}
	}

	// Generate go.mod
	if err := generateGoMod(*outDir); err != nil {
		log.Fatalf("generating go.mod: %v", err)
	}

	log.Println("Done.")
}

func generateGoMod(outDir string) error {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "module %s\n\n", grpcModule)
	fmt.Fprintf(&buf, "go 1.26\n\n")
	fmt.Fprintf(&buf, "require %s v1.79.1\n", stableModule)

	path := filepath.Join(outDir, "go.mod")
	log.Printf("  writing %s", path)
	return os.WriteFile(path, buf.Bytes(), 0644)
}

func generateShim(pkg *packages.Package, outDir string) error {
	stablePath := pkg.PkgPath
	sub := strings.TrimPrefix(stablePath, stableModule)
	sub = strings.TrimPrefix(sub, "/")

	grpcPath := grpcModule
	if sub != "" {
		grpcPath = grpcModule + "/" + sub
	}

	pkgName := pkg.Types.Name()

	// Determine the import alias for the stablerpc package
	stableAlias := "stable" + pkgName
	if pkgName == "grpc" {
		stableAlias = "stablerpc"
	}

	scope := pkg.Types.Scope()
	names := scope.Names()
	sort.Strings(names)

	// Collect exported symbols by kind
	var (
		typeAliases  []string
		funcDecls    []string
		constDecls   []string
		varDecls     []string
		extraImports = make(map[string]string) // path → alias
	)

	// Build a qualifier that renders types relative to the shim package.
	// Types from the same stablerpc package → unqualified (via alias)
	// Types from other stablerpc subpackages → need import
	// Types from stdlib → normal qualification
	qual := func(other *types.Package) string {
		if other == nil {
			return ""
		}
		otherPath := other.Path()
		if otherPath == stablePath {
			return "" // same package
		}
		// If it's a stablerpc subpackage, import it
		if strings.HasPrefix(otherPath, stableModule) {
			otherName := other.Name()
			extraImports[otherPath] = otherName
			return otherName
		}
		// Standard library or other packages
		extraImports[otherPath] = ""
		return other.Name()
	}

	for _, name := range names {
		obj := scope.Lookup(name)
		if obj == nil || !obj.Exported() {
			continue
		}

		switch obj := obj.(type) {
		case *types.TypeName:
			typeAliases = append(typeAliases, renderTypeAlias(name, obj, stableAlias, qual))

		case *types.Func:
			sig := obj.Type().(*types.Signature)
			if sig.Recv() != nil {
				continue // skip methods (they come with type aliases)
			}
			funcDecls = append(funcDecls, renderFuncForward(name, sig, stableAlias, qual))

		case *types.Const:
			constDecls = append(constDecls, renderConstForward(name, obj, stableAlias))

		case *types.Var:
			varDecls = append(varDecls, renderVarForward(name, obj, stableAlias, qual))
		}
	}

	// Build the output file
	var buf bytes.Buffer
	// NOTE: Do NOT use "Code generated" header — go fix skips directives
	// from generated files. These files are generated but must be treated
	// as hand-written by the go fix inline analyzer.
	fmt.Fprintf(&buf, "// Terminal release of %s.\n", grpcPath)
	fmt.Fprintf(&buf, "// All symbols forward to %s with //go:fix inline directives.\n", stablePath)
	fmt.Fprintf(&buf, "// Run `go fix ./...` to migrate to stablerpc-go.\n")
	fmt.Fprintf(&buf, "package %s\n\n", pkgName)

	// Imports
	fmt.Fprintf(&buf, "import (\n")
	fmt.Fprintf(&buf, "\t%s %q\n", stableAlias, stablePath)
	// Sort extra imports for determinism
	var importPaths []string
	for p := range extraImports {
		if p != stablePath {
			importPaths = append(importPaths, p)
		}
	}
	sort.Strings(importPaths)
	for _, p := range importPaths {
		alias := extraImports[p]
		if alias != "" && alias != filepath.Base(p) {
			fmt.Fprintf(&buf, "\t%s %q\n", alias, p)
		} else {
			fmt.Fprintf(&buf, "\t%q\n", p)
		}
	}
	fmt.Fprintf(&buf, ")\n\n")

	// Write sections
	if len(typeAliases) > 0 {
		fmt.Fprintf(&buf, "// Types\n\n")
		for _, s := range typeAliases {
			buf.WriteString(s)
			buf.WriteString("\n")
		}
	}

	if len(constDecls) > 0 {
		fmt.Fprintf(&buf, "// Constants\n\n")
		for _, s := range constDecls {
			buf.WriteString(s)
			buf.WriteString("\n")
		}
	}

	if len(varDecls) > 0 {
		fmt.Fprintf(&buf, "// Variables (not inline-able)\n\n")
		for _, s := range varDecls {
			buf.WriteString(s)
			buf.WriteString("\n")
		}
	}

	if len(funcDecls) > 0 {
		fmt.Fprintf(&buf, "// Functions\n\n")
		for _, s := range funcDecls {
			buf.WriteString(s)
			buf.WriteString("\n")
		}
	}

	// Write to file
	dir := filepath.Join(outDir, sub)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	filename := pkgName + ".go"
	path := filepath.Join(dir, filename)
	log.Printf("  writing %s (%d types, %d funcs, %d consts, %d vars)",
		path, len(typeAliases), len(funcDecls), len(constDecls), len(varDecls))

	return os.WriteFile(path, buf.Bytes(), 0644)
}

func renderTypeAlias(name string, tn *types.TypeName, stableAlias string, qual types.Qualifier) string {
	var buf strings.Builder
	if tn.IsAlias() {
		// Already an alias — re-alias to stablerpc.
		// No //go:fix inline: type alias inlining produces identity
		// transforms (same type via alias) and causes merge conflicts
		// with function inlines that add the same import.
		fmt.Fprintf(&buf, "type %s = %s.%s\n", name, stableAlias, name)
	} else {
		// Named type — create type alias (no //go:fix inline for same reason)
		named, ok := tn.Type().(*types.Named)
		if ok && named.TypeParams() != nil && named.TypeParams().Len() > 0 {
			// Generic type — need type parameters
			tparams := named.TypeParams()
			fmt.Fprintf(&buf, "type %s[", name)
			for i := 0; i < tparams.Len(); i++ {
				if i > 0 {
					buf.WriteString(", ")
				}
				tp := tparams.At(i)
				constraint := types.TypeString(tp.Constraint(), qual)
				fmt.Fprintf(&buf, "%s %s", tp.Obj().Name(), constraint)
			}
			fmt.Fprintf(&buf, "] = %s.%s[", stableAlias, name)
			for i := 0; i < tparams.Len(); i++ {
				if i > 0 {
					buf.WriteString(", ")
				}
				tp := tparams.At(i)
				buf.WriteString(tp.Obj().Name())
			}
			buf.WriteString("]\n")
		} else {
			fmt.Fprintf(&buf, "type %s = %s.%s\n", name, stableAlias, name)
		}
	}
	return buf.String()
}

func renderFuncForward(name string, sig *types.Signature, stableAlias string, qual types.Qualifier) string {
	var buf strings.Builder

	fmt.Fprintf(&buf, "//go:fix inline\n")
	fmt.Fprintf(&buf, "func %s(", name)

	// Parameters
	params := sig.Params()
	paramNames := make([]string, params.Len())
	for i := 0; i < params.Len(); i++ {
		if i > 0 {
			buf.WriteString(", ")
		}
		p := params.At(i)
		pname := p.Name()
		if pname == "" || pname == "_" {
			pname = fmt.Sprintf("p%d", i)
		}
		paramNames[i] = pname

		if sig.Variadic() && i == params.Len()-1 {
			sliceType, ok := p.Type().(*types.Slice)
			if ok {
				fmt.Fprintf(&buf, "%s ...%s", pname, types.TypeString(sliceType.Elem(), qual))
			} else {
				fmt.Fprintf(&buf, "%s %s", pname, types.TypeString(p.Type(), qual))
			}
		} else {
			fmt.Fprintf(&buf, "%s %s", pname, types.TypeString(p.Type(), qual))
		}
	}
	buf.WriteString(")")

	// Returns
	results := sig.Results()
	if results.Len() > 0 {
		buf.WriteString(" ")
		if results.Len() == 1 && results.At(0).Name() == "" {
			buf.WriteString(types.TypeString(results.At(0).Type(), qual))
		} else {
			buf.WriteString("(")
			for i := 0; i < results.Len(); i++ {
				if i > 0 {
					buf.WriteString(", ")
				}
				r := results.At(i)
				if r.Name() != "" {
					fmt.Fprintf(&buf, "%s %s", r.Name(), types.TypeString(r.Type(), qual))
				} else {
					buf.WriteString(types.TypeString(r.Type(), qual))
				}
			}
			buf.WriteString(")")
		}
	}

	// Body
	buf.WriteString(" {\n")
	if results.Len() > 0 {
		buf.WriteString("\treturn ")
	} else {
		buf.WriteString("\t")
	}
	fmt.Fprintf(&buf, "%s.%s(", stableAlias, name)
	for i := 0; i < params.Len(); i++ {
		if i > 0 {
			buf.WriteString(", ")
		}
		if sig.Variadic() && i == params.Len()-1 {
			fmt.Fprintf(&buf, "%s...", paramNames[i])
		} else {
			buf.WriteString(paramNames[i])
		}
	}
	buf.WriteString(")\n}\n")

	return buf.String()
}

func renderConstForward(name string, c *types.Const, stableAlias string) string {
	var buf strings.Builder
	fmt.Fprintf(&buf, "//go:fix inline\n")
	fmt.Fprintf(&buf, "const %s = %s.%s\n", name, stableAlias, name)
	return buf.String()
}

func renderVarForward(name string, v *types.Var, stableAlias string, qual types.Qualifier) string {
	var buf strings.Builder
	fmt.Fprintf(&buf, "var %s = %s.%s\n", name, stableAlias, name)
	return buf.String()
}
