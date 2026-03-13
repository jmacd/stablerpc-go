// stablerpc-toolkit provides AST-based Go source rewriting primitives
// for the stablerpc-go production process. It can be used as a CLI tool
// or as a library by the deterministic runner.
//
// Usage:
//
//	stablerpc-toolkit <command> [flags]
//
// Commands:
//
//	query       Inspect Go source files (find interfaces, structs, etc.)
//	seal        Seal an interface with an unexported method
//	rename      Rename a declaration or all identifier occurrences
//	convert     Convert const→func, const→var, etc.
//	inject      Copy a compat file into the target directory
//	rewrite     Rewrite import paths
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/jmacd/stablerpc-go/cmd/stablerpc-toolkit/runner"
	"github.com/jmacd/stablerpc-go/cmd/stablerpc-toolkit/toolkit"
	modzip "golang.org/x/mod/zip"
	"golang.org/x/mod/module"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "query":
		runQuery(args)
	case "seal":
		runSeal(args)
	case "convert":
		runConvert(args)
	case "run":
		runInstructions(args)
	case "modzip":
		runModzip(args)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage: stablerpc-toolkit <command> [flags]")
	fmt.Fprintln(os.Stderr, "Commands: query, seal, convert, run")
}

func runQuery(args []string) {
	fs := flag.NewFlagSet("query", flag.ExitOnError)
	file := fs.String("file", "", "Go source file to inspect")
	what := fs.String("what", "", "What to query: interface, struct, has-embedded, fields, methods, const, func-type")
	name := fs.String("name", "", "Name of the declaration to find")
	embedded := fs.String("embedded", "", "For has-embedded: name of the embedded type")
	fs.Parse(args)

	if *file == "" || *what == "" {
		fs.Usage()
		os.Exit(1)
	}

	gf, err := toolkit.ParseFile(*file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse error: %v\n", err)
		os.Exit(1)
	}

	switch *what {
	case "interface":
		ts, _ := toolkit.FindInterface(gf, *name)
		outputJSON(map[string]any{"found": ts != nil, "name": *name})

	case "struct":
		ts, _ := toolkit.FindStruct(gf, *name)
		outputJSON(map[string]any{"found": ts != nil, "name": *name})

	case "has-embedded":
		result := toolkit.HasEmbedded(gf, *name, *embedded)
		outputJSON(map[string]any{"interface": *name, "embedded": *embedded, "result": result})

	case "fields":
		fields := toolkit.StructFields(gf, *name)
		outputJSON(map[string]any{"struct": *name, "fields": fields})

	case "methods":
		methods := toolkit.InterfaceMethods(gf, *name)
		outputJSON(map[string]any{"interface": *name, "methods": methods})

	case "const":
		gd, _ := toolkit.FindConstDecl(gf, *name)
		outputJSON(map[string]any{"found": gd != nil, "name": *name})

	case "func-type":
		ts, _ := toolkit.FindFuncType(gf, *name)
		outputJSON(map[string]any{"found": ts != nil, "name": *name})

	default:
		fmt.Fprintf(os.Stderr, "unknown query type: %s\n", *what)
		os.Exit(1)
	}
}

func runSeal(args []string) {
	fs := flag.NewFlagSet("seal", flag.ExitOnError)
	file := fs.String("file", "", "Go source file")
	iface := fs.String("interface", "", "Interface to seal")
	method := fs.String("method", "", "Unexported seal method name")
	marker := fs.String("marker", "", "Method name that identifies implementing structs (e.g., RecvMsg)")
	fs.Parse(args)

	if *file == "" || *iface == "" || *method == "" {
		fs.Usage()
		os.Exit(1)
	}

	gf, err := toolkit.ParseFile(*file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse error: %v\n", err)
		os.Exit(1)
	}

	if err := toolkit.SealInterface(gf, *iface, *method, *marker); err != nil {
		fmt.Fprintf(os.Stderr, "seal error: %v\n", err)
		os.Exit(1)
	}

	if err := gf.WriteFile(); err != nil {
		fmt.Fprintf(os.Stderr, "write error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("sealed interface %s with method %s\n", *iface, *method)
}

func runConvert(args []string) {
	fs := flag.NewFlagSet("convert", flag.ExitOnError)
	file := fs.String("file", "", "Go source file")
	what := fs.String("what", "", "Conversion: const-to-var, const-to-func")
	name := fs.String("name", "", "Name of the const")
	retType := fs.String("return-type", "string", "Return type (for const-to-func)")
	fs.Parse(args)

	if *file == "" || *what == "" || *name == "" {
		fs.Usage()
		os.Exit(1)
	}

	gf, err := toolkit.ParseFile(*file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse error: %v\n", err)
		os.Exit(1)
	}

	switch *what {
	case "const-to-var":
		err = toolkit.ConstToVar(gf, *name)
	case "const-to-func":
		err = toolkit.ConstToFunc(gf, *name, *retType)
	default:
		fmt.Fprintf(os.Stderr, "unknown conversion: %s\n", *what)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "convert error: %v\n", err)
		os.Exit(1)
	}

	if err := gf.WriteFile(); err != nil {
		fmt.Fprintf(os.Stderr, "write error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("converted %s %s\n", *what, *name)
}

func outputJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func runInstructions(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	instructions := fs.String("instructions", "", "Path to YAML instruction file")
	dir := fs.String("dir", ".", "Target directory containing Go source")
	baseDir := fs.String("base", "", "Base directory for resolving relative patch paths (defaults to parent of instruction file)")
	verbose := fs.Bool("v", true, "Verbose output")
	fs.Parse(args)

	if *instructions == "" {
		fs.Usage()
		os.Exit(1)
	}

	inst, err := runner.LoadInstructions(*instructions)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	base := *baseDir
	if base == "" {
		// Default to the grandparent of the instruction file
		// (instructions/v1.x.y.yaml → project root)
		abs, _ := filepath.Abs(*instructions)
		base = filepath.Dir(filepath.Dir(abs))
	}

	absDir, err := filepath.Abs(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error resolving dir: %v\n", err)
		os.Exit(1)
	}

	r := &runner.Runner{
		Dir:     absDir,
		BaseDir: base,
		Verbose: *verbose,
	}

	if err := r.Run(inst); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ %s → %s complete\n", inst.Transition.From, inst.Transition.To)
}

func runModzip(args []string) {
	fs := flag.NewFlagSet("modzip", flag.ExitOnError)
	module := fs.String("module", "", "Module path (e.g., stablerpc.io/grpc)")
	version := fs.String("version", "", "Module version (e.g., v1.2.0)")
	dir := fs.String("dir", "", "Directory containing the module source")
	out := fs.String("out", "", "Output zip file path")
	fs.Parse(args)

	if *module == "" || *version == "" || *dir == "" || *out == "" {
		fs.Usage()
		os.Exit(1)
	}

	if err := createModuleZip(*module, *version, *dir, *out); err != nil {
		fmt.Fprintf(os.Stderr, "modzip error: %v\n", err)
		os.Exit(1)
	}
}

func createModuleZip(modulePath, version, srcDir, outPath string) error {
	prefix := fmt.Sprintf("%s@%s/", modulePath, version)

	var files []modzip.File
	err := filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		files = append(files, zipFileEntry{
			path:    prefix + rel,
			absPath: path,
			size:    info.Size(),
		})
		return nil
	})
	if err != nil {
		return err
	}

	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()

	return modzip.Create(f, module.Version{Path: modulePath, Version: version}, files)
}

type zipFileEntry struct {
	path    string
	absPath string
	size    int64
}

func (z zipFileEntry) Path() string                 { return z.path }
func (z zipFileEntry) Lstat() (os.FileInfo, error)  { return os.Lstat(z.absPath) }
func (z zipFileEntry) Open() (io.ReadCloser, error) { return os.Open(z.absPath) }
