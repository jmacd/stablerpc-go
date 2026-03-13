package toolkit

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// InjectFile copies a source file to the target directory, optionally
// rewriting import paths. If the destination already exists, it is
// overwritten. Subdirectories are created as needed.
func InjectFile(srcPath, dstDir string, importRewrites map[string]string) error {
	src, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("inject: open %s: %w", srcPath, err)
	}
	defer src.Close()

	content, err := io.ReadAll(src)
	if err != nil {
		return err
	}

	text := string(content)
	for oldImport, newImport := range importRewrites {
		text = strings.ReplaceAll(text, oldImport, newImport)
	}

	dstPath := filepath.Join(dstDir, filepath.Base(srcPath))
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}

	return os.WriteFile(dstPath, []byte(text), 0o644)
}

// InjectFileRelative copies a source file preserving its relative path
// from the source root to the destination directory.
// E.g., InjectFileRelative("patches/v1.2.0", "internal/serviceconfig/x.go", "output/")
// creates "output/internal/serviceconfig/x.go".
func InjectFileRelative(srcRoot, relPath, dstDir string, importRewrites map[string]string) error {
	srcPath := filepath.Join(srcRoot, relPath)
	src, err := os.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("inject: read %s: %w", srcPath, err)
	}

	text := string(src)
	for oldImport, newImport := range importRewrites {
		text = strings.ReplaceAll(text, oldImport, newImport)
	}

	dstPath := filepath.Join(dstDir, relPath)
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}

	return os.WriteFile(dstPath, []byte(text), 0o644)
}
