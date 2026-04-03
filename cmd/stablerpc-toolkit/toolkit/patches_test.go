package toolkit_test

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"golang.org/x/mod/module"
	modzip "golang.org/x/mod/zip"
)

// TestPatchLayering verifies the cumulative patch application logic:
// patches at or before the target version are applied in version order,
// and later versions overwrite earlier files with the same relative path.
func TestPatchLayering(t *testing.T) {
	// Simulate the patch directory structure
	patchesDir := t.TempDir()
	targetDir := t.TempDir()

	// Create patch versions with some overlapping filenames
	writePatchFile(t, patchesDir, "v1.6.0", "grpclb_compat.go", `package grpc
const Backend = 0
const GRPCLB = 1
`)
	writePatchFile(t, patchesDir, "v1.12.0", "channelz_adapter.go", `package grpc
type channelzChannel struct{}
`)
	writePatchFile(t, patchesDir, "v1.13.0", "channelz_adapter.go", `package grpc
// v1.13.0 version imports internal/channelz
type channelzChannel struct{}
`)
	writePatchFile(t, patchesDir, "v1.30.0", "grpclb_compat.go", `package grpc
const Backend = 0
const GRPCLB = 1
func RoundRobin() {}
`)

	// Apply patches up to v1.30.0
	applyPatches(t, patchesDir, targetDir, "v1.30.0")

	// grpclb_compat.go should be v1.30.0 version (overwrites v1.6.0)
	assertFileContains(t, targetDir, "grpclb_compat.go", "RoundRobin")
	assertFileContains(t, targetDir, "grpclb_compat.go", "Backend")

	// channelz_adapter.go should be v1.13.0 version (overwrites v1.12.0)
	assertFileContains(t, targetDir, "channelz_adapter.go", "v1.13.0 version")
}

// TestPatchLayeringSubdirectories verifies patches with subdirectory structure
// are applied correctly (e.g., patches/v1.30.0/naming/naming.go).
func TestPatchLayeringSubdirectories(t *testing.T) {
	patchesDir := t.TempDir()
	targetDir := t.TempDir()

	writePatchFile(t, patchesDir, "v1.30.0", "naming/naming.go", `package naming
type Resolver interface{}
`)

	applyPatches(t, patchesDir, targetDir, "v1.30.0")

	assertFileContains(t, targetDir, "naming/naming.go", "Resolver")
}

// TestPatchCollisionDetection identifies when a later patch version
// overwrites an earlier one with the same filename. This is a common
// bug pattern — the later version may omit symbols from the earlier one.
func TestPatchCollisionDetection(t *testing.T) {
	patchesDir := t.TempDir()

	writePatchFile(t, patchesDir, "v1.46.0", "dialoptions_removed_compat.go", `package grpc
func WithBalancerName() {}
func WithChannelzParentID() {}
`)
	writePatchFile(t, patchesDir, "v1.60.0", "dialoptions_removed_compat.go", `package grpc
func WithServiceConfig() {}
func WithBalancerName() {}
func WithChannelzParentID() {}
`)

	collisions := detectPatchCollisions(patchesDir)

	if len(collisions) == 0 {
		t.Fatal("expected to detect filename collision")
	}

	found := false
	for _, c := range collisions {
		if c.RelPath == "dialoptions_removed_compat.go" {
			found = true
			if c.EarlierVersion != "v1.46.0" || c.LaterVersion != "v1.60.0" {
				t.Errorf("wrong versions: %s overwrites %s", c.LaterVersion, c.EarlierVersion)
			}
		}
	}
	if !found {
		t.Error("collision not detected for dialoptions_removed_compat.go")
	}
}

// TestModuleZipContainsAllFiles verifies that createModuleZip includes
// all .go files from the source directory, including patch-added files
// and subdirectory packages.
func TestModuleZipContainsAllFiles(t *testing.T) {
	srcDir := t.TempDir()

	// Create a mini module with root files and subpackages
	writeFile(t, srcDir, "go.mod", "module example.com/test\ngo 1.21\n")
	writeFile(t, srcDir, "main.go", "package test\nfunc Main() {}\n")
	writeFile(t, srcDir, "channelz_adapter.go", "package test\ntype adapter struct{}\n")
	writeFile(t, srcDir, "naming/naming.go", "package naming\ntype Resolver interface{}\n")
	writeFile(t, srcDir, "internal/serviceconfig/sc.go", "package serviceconfig\ntype MC struct{}\n")

	// Create the module ZIP
	zipPath := filepath.Join(t.TempDir(), "test.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	mv := module.Version{Path: "example.com/test", Version: "v1.0.0"}
	if err := modzip.CreateFromDir(f, mv, srcDir); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()

	// Read the ZIP and verify contents
	files := listZipFiles(t, zipPath)
	prefix := "example.com/test@v1.0.0/"

	expectedFiles := []string{
		"go.mod",
		"main.go",
		"channelz_adapter.go",
		"naming/naming.go",
		"internal/serviceconfig/sc.go",
	}

	for _, expected := range expectedFiles {
		fullPath := prefix + expected
		if !containsString(files, fullPath) {
			t.Errorf("module ZIP missing file: %s\nHave: %v", expected, files)
		}
	}
}

// TestModuleZipExcludesNestedGoMod verifies that nested go.mod files
// (from multi-module repos) are excluded from the module ZIP, per the
// Go module zip spec.
func TestModuleZipExcludesNestedGoMod(t *testing.T) {
	srcDir := t.TempDir()

	writeFile(t, srcDir, "go.mod", "module example.com/test\ngo 1.21\n")
	writeFile(t, srcDir, "main.go", "package test\n")
	writeFile(t, srcDir, "sub/go.mod", "module example.com/test/sub\ngo 1.21\n")
	writeFile(t, srcDir, "sub/sub.go", "package sub\n")

	zipPath := filepath.Join(t.TempDir(), "test.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	mv := module.Version{Path: "example.com/test", Version: "v1.0.0"}
	if err := modzip.CreateFromDir(f, mv, srcDir); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()

	files := listZipFiles(t, zipPath)
	prefix := "example.com/test@v1.0.0/"

	// sub/ should be excluded because it has its own go.mod
	for _, fp := range files {
		if strings.Contains(fp, "sub/") {
			t.Errorf("nested module files should be excluded, found: %s", fp)
		}
	}

	// Root files should still be present
	if !containsString(files, prefix+"main.go") {
		t.Errorf("root main.go should be in ZIP")
	}
}

// --- Patch collision detection ---

type PatchCollision struct {
	RelPath        string
	EarlierVersion string
	LaterVersion   string
}

// detectPatchCollisions scans a patches directory and returns all cases
// where a later version overwrites a file from an earlier version.
func detectPatchCollisions(patchesDir string) []PatchCollision {
	// Collect all relative paths per version
	type versionFile struct {
		version string
		relPath string
	}

	filesByPath := make(map[string][]string) // relPath → []version

	entries, _ := os.ReadDir(patchesDir)
	versions := make([]string, 0)
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "v") {
			versions = append(versions, e.Name())
		}
	}
	sort.Slice(versions, func(i, j int) bool {
		return semverLess(versions[i], versions[j])
	})

	for _, ver := range versions {
		verDir := filepath.Join(patchesDir, ver)
		filepath.Walk(verDir, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			rel, _ := filepath.Rel(verDir, path)
			filesByPath[rel] = append(filesByPath[rel], ver)
			return nil
		})
	}

	var collisions []PatchCollision
	for relPath, vers := range filesByPath {
		if len(vers) > 1 {
			for i := 1; i < len(vers); i++ {
				collisions = append(collisions, PatchCollision{
					RelPath:        relPath,
					EarlierVersion: vers[i-1],
					LaterVersion:   vers[i],
				})
			}
		}
	}
	return collisions
}

// --- Patch application (mirrors stablerpc-step.sh logic) ---

func applyPatches(t *testing.T, patchesDir, targetDir, nextTag string) {
	t.Helper()

	entries, err := os.ReadDir(patchesDir)
	if err != nil {
		t.Fatal(err)
	}

	// Collect and sort version dirs
	var versionDirs []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "v") {
			versionDirs = append(versionDirs, e.Name())
		}
	}
	sort.Slice(versionDirs, func(i, j int) bool {
		return semverLess(versionDirs[i], versionDirs[j])
	})

	for _, ver := range versionDirs {
		if !semverLessOrEqual(ver, nextTag) {
			continue
		}
		verDir := filepath.Join(patchesDir, ver)
		filepath.Walk(verDir, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			rel, _ := filepath.Rel(verDir, path)
			dst := filepath.Join(targetDir, rel)
			os.MkdirAll(filepath.Dir(dst), 0o755)
			data, _ := os.ReadFile(path)
			os.WriteFile(dst, data, 0o644)
			return nil
		})
	}
}

// --- Helpers ---

func writePatchFile(t *testing.T, patchesDir, version, relPath, content string) {
	t.Helper()
	dir := filepath.Join(patchesDir, version, filepath.Dir(relPath))
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(patchesDir, version, relPath), []byte(content), 0o644)
}

func writeFile(t *testing.T, baseDir, relPath, content string) {
	t.Helper()
	fullPath := filepath.Join(baseDir, relPath)
	os.MkdirAll(filepath.Dir(fullPath), 0o755)
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertFileContains(t *testing.T, dir, relPath, substr string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, relPath))
	if err != nil {
		t.Fatalf("file %s not found: %v", relPath, err)
	}
	if !strings.Contains(string(data), substr) {
		t.Errorf("file %s does not contain %q\nContent: %s", relPath, substr, string(data))
	}
}

func listZipFiles(t *testing.T, zipPath string) []string {
	t.Helper()
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var files []string
	for _, f := range r.File {
		files = append(files, f.Name)
	}
	return files
}

func containsString(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}

// semverLess compares two semver strings (v1.X.Y format).
func semverLess(a, b string) bool {
	pa := parseSemver(a)
	pb := parseSemver(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			return pa[i] < pb[i]
		}
	}
	return false
}

func semverLessOrEqual(a, b string) bool {
	return a == b || semverLess(a, b)
}

func parseSemver(v string) [3]int {
	v = strings.TrimPrefix(v, "v")
	parts := strings.SplitN(v, ".", 3)
	var result [3]int
	for i, p := range parts {
		if i < 3 {
			fmt.Sscanf(p, "%d", &result[i])
		}
	}
	return result
}

// Ensure io import is used (for future proxy tests)
var _ = io.Discard

// TestRealPatchCollisionsHaveCompleteSymbols scans the actual patches/
// directory in the repo and verifies that when a later version overwrites
// an earlier file, the later version's ENTIRE patch set contains all
// exported symbols from the earlier version. Symbols may be provided by
// a different file at the same version (e.g., NewGRPCLBBalancer moves
// from balancer_removed_compat.go to grpclb_compat.go at v1.30.0).
func TestRealPatchCollisionsHaveCompleteSymbols(t *testing.T) {
	repoRoot := findRepoRoot(t)
	patchesDir := filepath.Join(repoRoot, "patches")
	if _, err := os.Stat(patchesDir); os.IsNotExist(err) {
		t.Skip("patches/ directory not found — not running from repo root")
	}

	collisions := detectPatchCollisions(patchesDir)

	// Collect ALL symbols exported at each version (across all files)
	versionSymbols := make(map[string]map[string]bool)
	entries, _ := os.ReadDir(patchesDir)
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), "v") {
			continue
		}
		ver := e.Name()
		versionSymbols[ver] = make(map[string]bool)
		verDir := filepath.Join(patchesDir, ver)
		filepath.Walk(verDir, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			for _, sym := range extractExportedGoSymbols(t, path) {
				versionSymbols[ver][sym] = true
			}
			return nil
		})
	}

	for _, c := range collisions {
		earlierPath := filepath.Join(patchesDir, c.EarlierVersion, c.RelPath)
		earlierSymbols := extractExportedGoSymbols(t, earlierPath)

		// Check if the later version provides each symbol ANYWHERE
		laterAllSymbols := versionSymbols[c.LaterVersion]

		for _, sym := range earlierSymbols {
			if !laterAllSymbols[sym] {
				t.Errorf("patch collision: %s/%s overwrites %s/%s — symbol %q not found in any %s patch file",
					c.LaterVersion, c.RelPath, c.EarlierVersion, c.RelPath, sym, c.LaterVersion)
			}
		}
	}
}

// extractExportedGoSymbols finds exported package-level func/type/const/var
// names in a .go file. Methods on unexported receiver types are excluded
// since they're implementation details, not public API.
func extractExportedGoSymbols(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}

	var symbols []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		for _, prefix := range []string{"func ", "type ", "const ", "var "} {
			if !strings.HasPrefix(line, prefix) {
				continue
			}
			rest := strings.TrimPrefix(line, prefix)
			// Skip methods on unexported receiver types: "func (x *foo) Bar()"
			if prefix == "func " && strings.HasPrefix(rest, "(") {
				// Extract receiver type name
				idx := strings.Index(rest, ")")
				if idx < 0 {
					continue
				}
				recv := rest[1:idx]
				recv = strings.TrimLeft(recv, " ")
				// Get type name (skip var name and pointer)
				parts := strings.Fields(recv)
				typeName := parts[len(parts)-1]
				typeName = strings.TrimPrefix(typeName, "*")
				// If receiver type is unexported, skip this method
				if len(typeName) > 0 && typeName[0] >= 'a' && typeName[0] <= 'z' {
					continue
				}
			}
			name := extractSymbolName(rest)
			if name != "" && name[0] >= 'A' && name[0] <= 'Z' {
				symbols = append(symbols, name)
			}
		}
	}
	return symbols
}

// extractSymbolName gets the exported symbol name from a declaration line.
func extractSymbolName(s string) string {
s = strings.TrimSpace(s)
// Skip receiver: "(x *Type) Name..."
if strings.HasPrefix(s, "(") {
idx := strings.Index(s, ")")
if idx < 0 {
return ""
}
s = strings.TrimSpace(s[idx+1:])
}
// Get first identifier
var name strings.Builder
for _, c := range s {
if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
name.WriteRune(c)
} else {
break
}
}
return name.String()
}

func findRepoRoot(t *testing.T) string {
t.Helper()
// Walk up from the toolkit directory to find patches/
dir, _ := os.Getwd()
for {
if _, err := os.Stat(filepath.Join(dir, "patches")); err == nil {
return dir
}
parent := filepath.Dir(dir)
if parent == dir {
// Also try the known path
known := "/home/jmacdonald/src/otel/go-play"
if _, err := os.Stat(filepath.Join(known, "patches")); err == nil {
return known
}
t.Skip("could not find repo root with patches/")
}
dir = parent
}
}

