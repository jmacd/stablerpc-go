package toolkit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRelocateType(t *testing.T) {
	srcDir := t.TempDir()
	dstDir := filepath.Join(t.TempDir(), "internal", "impl")

	src := `package status

import (
	"fmt"
	spb "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc/codes"
)

type Status struct {
	s *spb.Status
}

func (s *Status) Code() codes.Code {
	if s == nil || s.s == nil {
		return codes.OK
	}
	return codes.Code(s.s.Code)
}

func (s *Status) Message() string {
	if s == nil || s.s == nil {
		return ""
	}
	return s.s.Message
}

func New(c codes.Code, msg string) *Status {
	return &Status{s: &spb.Status{Code: int32(c), Message: msg}}
}

func Errorf(c codes.Code, format string, a ...interface{}) error {
	return fmt.Errorf("code=%d: "+format, append([]interface{}{c}, a...)...)
}
`
	srcPath := filepath.Join(srcDir, "status.go")
	if err := os.WriteFile(srcPath, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	gf, err := ParseFile(srcPath)
	if err != nil {
		t.Fatal(err)
	}

	renames, err := RelocateType(gf, "Status", dstDir, "impl", "status_impl.go")
	if err != nil {
		t.Fatal(err)
	}

	if renames["s"] != "S" {
		t.Errorf("expected s→S rename, got %v", renames)
	}

	dstContent, err := os.ReadFile(filepath.Join(dstDir, "status_impl.go"))
	if err != nil {
		t.Fatal(err)
	}
	dst := string(dstContent)

	if !strings.Contains(dst, "package impl") {
		t.Error("missing package declaration")
	}
	if !strings.Contains(dst, "type Status struct") {
		t.Error("missing Status struct")
	}
	if !strings.Contains(dst, "S *spb.Status") || strings.Contains(dst, "s *spb.Status") {
		t.Errorf("field not exported:\n%s", dst)
	}
	if !strings.Contains(dst, "func (s *Status) Code()") {
		t.Error("missing Code method")
	}
	if !strings.Contains(dst, "s.S") {
		t.Errorf("field ref not exported in method:\n%s", dst)
	}
	if !strings.Contains(dst, "func New(") {
		t.Error("missing New function (constructs Status)")
	}
	if !strings.Contains(dst, "func Errorf(") {
		t.Error("Errorf should be relocated (all exported functions move)")
	}
}
