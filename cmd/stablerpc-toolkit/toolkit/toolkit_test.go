package toolkit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFuncTypeToInterface(t *testing.T) {
	src := `package grpc

// DialOption configures a Dial call.
type DialOption func(*dialOptions)

type dialOptions struct {
	insecure bool
}

func WithInsecure() DialOption {
	return func(o *dialOptions) {
		o.insecure = true
	}
}
`
	dir := t.TempDir()
	path := filepath.Join(dir, "clientconn.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	gf, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}

	err = FuncTypeToInterface(gf, "DialOption", "*dialOptions", "apply", "funcDialOption", "newFuncDialOption", "EmptyDialOption")
	if err != nil {
		t.Fatal(err)
	}

	// Wrap func literals.
	n := WrapFuncLiterals(gf, "*dialOptions", "newFuncDialOption")
	if n != 1 {
		t.Fatalf("expected 1 func literal wrapped, got %d", n)
	}

	if err := gf.WriteFile(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	result := string(data)

	// Check that the interface was created.
	if !strings.Contains(result, "type DialOption interface") {
		t.Error("missing DialOption interface")
	}
	if !strings.Contains(result, "apply(*dialOptions)") {
		t.Error("missing apply method in interface")
	}

	// Check adapter struct.
	if !strings.Contains(result, "type funcDialOption struct") {
		t.Error("missing funcDialOption struct")
	}

	// Check empty struct.
	if !strings.Contains(result, "type EmptyDialOption struct") {
		t.Error("missing EmptyDialOption struct")
	}

	// Check constructor.
	if !strings.Contains(result, "func newFuncDialOption(") {
		t.Error("missing newFuncDialOption constructor")
	}

	// Check func literal was wrapped.
	if !strings.Contains(result, "newFuncDialOption(func(o *dialOptions)") {
		t.Error("func literal not wrapped with constructor")
	}
}

func TestFuncTypeToInterface_AlreadyInterface(t *testing.T) {
	src := `package grpc

type DialOption interface {
	apply(*dialOptions)
}

type dialOptions struct{}
`
	dir := t.TempDir()
	path := filepath.Join(dir, "clientconn.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	gf, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}

	// Should fail because DialOption is not a func type.
	err = FuncTypeToInterface(gf, "DialOption", "*dialOptions", "apply", "funcDialOption", "newFuncDialOption", "EmptyDialOption")
	if err == nil {
		t.Fatal("expected error for non-func type, got nil")
	}
}

func TestWrapFuncLiterals_NoDoubleWrap(t *testing.T) {
	src := `package grpc

func WithInsecure() DialOption {
	return newFuncDialOption(func(o *dialOptions) {
		o.insecure = true
	})
}
`
	dir := t.TempDir()
	path := filepath.Join(dir, "opts.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	gf, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}

	n := WrapFuncLiterals(gf, "*dialOptions", "newFuncDialOption")
	if n != 0 {
		t.Fatalf("expected 0 (already wrapped), got %d", n)
	}
}

func TestStructToSealedInterface(t *testing.T) {
	src := `package grpc

// ServiceConfig is the config.
type ServiceConfig struct {
	Methods map[string]MethodConfig
	LB      *string
}
`
	dir := t.TempDir()
	path := filepath.Join(dir, "rpc_util.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	gf, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}

	fieldRenames := map[string]string{
		"Methods": "methods",
		"LB":      "lbPolicy",
	}

	err = StructToSealedInterface(gf, "ServiceConfig", "serviceConfigImpl", fieldRenames)
	if err != nil {
		t.Fatal(err)
	}

	if err := gf.WriteFile(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	result := string(data)

	// Check struct was renamed.
	if !strings.Contains(result, "serviceConfigImpl") {
		t.Error("struct not renamed to serviceConfigImpl")
	}
	if strings.Contains(result, "type ServiceConfig struct") {
		t.Error("old struct name still present")
	}

	// Check fields were renamed.
	if strings.Contains(result, "\tMethods ") {
		t.Error("Methods field not renamed")
	}
	if !strings.Contains(result, "methods") {
		t.Error("methods field not present")
	}
	if !strings.Contains(result, "lbPolicy") {
		t.Error("lbPolicy field not present")
	}
}

func TestRemovePointerToTypeInDir(t *testing.T) {
	dir := t.TempDir()

	src := `package grpc

func doStuff(sc *ServiceConfig) *ServiceConfig {
	var x *ServiceConfig
	return x
}
`
	path := filepath.Join(dir, "test.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	n, err := RemovePointerToTypeInDir(dir, "ServiceConfig")
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected 1 file modified, got %d", n)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	result := string(data)

	if strings.Contains(result, "*ServiceConfig") {
		t.Error("*ServiceConfig still present")
	}
	if !strings.Contains(result, "ServiceConfig") {
		t.Error("ServiceConfig missing entirely")
	}
}

func TestRenameStructLiteralInDir(t *testing.T) {
	dir := t.TempDir()

	src := `package grpc

func newSC() ServiceConfig {
	return ServiceConfig{
		Methods: m,
	}
}
`
	path := filepath.Join(dir, "test.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	n, err := RenameStructLiteralInDir(dir, "ServiceConfig", "serviceConfigImpl")
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected 1 file modified, got %d", n)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	result := string(data)

	if !strings.Contains(result, "serviceConfigImpl{") {
		t.Error("struct literal not renamed")
	}
}

func TestRemoveAddressOfInDir(t *testing.T) {
	dir := t.TempDir()

	src := `package grpc

func test() {
	var sc ServiceConfig
	x := &sc
	_ = x
}
`
	path := filepath.Join(dir, "test.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	n, err := RemoveAddressOfInDir(dir, "sc", []string{"test.go"})
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected 1 file modified, got %d", n)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	result := string(data)

	if strings.Contains(result, "&sc") {
		t.Error("&sc still present")
	}
}
