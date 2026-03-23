package runner

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// InstructionFile is the top-level structure of a per-version instruction YAML.
type InstructionFile struct {
	Transition Transition `yaml:"transition"`
	Context    string     `yaml:"context"`
	Steps      []Step     `yaml:"steps"`
	Notes      string     `yaml:"previous_iteration_notes"`
}

// Transition identifies the grpc-go version transition.
type Transition struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
}

// Step is a single transformation step.
type Step struct {
	Action      string `yaml:"action"`
	Description string `yaml:"description"`
	Condition   string `yaml:"condition"`

	// Common targeting.
	Target Target `yaml:"target"`
	Source string `yaml:"source"`

	// seal-interface
	SealMethod string `yaml:"seal_method"`
	Marker     string `yaml:"marker"`

	// struct-to-sealed-interface
	ImplName      string                  `yaml:"impl_name"`
	PatchSource   string                  `yaml:"patch_source"`
	FieldRewrites map[string]FieldRewrite `yaml:"field_rewrites"`
	AffectedFiles []string                `yaml:"affected_files"`

	// functype-to-interface
	ParamType        string  `yaml:"param_type"`
	Method           string  `yaml:"method"`
	Adapter          string  `yaml:"adapter"`
	Constructor      string  `yaml:"constructor"`
	Empty            string  `yaml:"empty"`
	CallSiteRewrites []Fixup `yaml:"call_site_rewrites"`

	// const-to-func, const-to-var
	ReturnType      string  `yaml:"return_type"`
	DependentFixups []Fixup `yaml:"dependent_fixups"`

	// add-field
	FieldName string `yaml:"field_name"`
	FieldType string `yaml:"field_type"`
	Import    string `yaml:"import"`

	// struct-to-alias
	TargetDir   string `yaml:"target_dir"`
	TargetFile  string `yaml:"target_file"`
	TargetPkg   string `yaml:"target_pkg"`
	ImportPath  string `yaml:"import_path"`
	ImportAlias string `yaml:"import_alias"`

	// relocate-type: where to write the forwarding file (if different from source dir)
	ForwardingDir string `yaml:"forwarding_dir"`

	// wrap-composite-literal
	WrapTypes []WrapType `yaml:"wrap_types"`

	// rewrite-value-to-call
	PkgName string `yaml:"pkg_name"` // Go package name (e.g., "grpc")

	// rename
	OldName string `yaml:"old_name"`
	NewName string `yaml:"new_name"`

	// retain-const
	Value string `yaml:"value"`

	// rewrite-imports, inject-file
	From           string            `yaml:"from"`
	To             string            `yaml:"to"`
	ImportRewrites map[string]string `yaml:"import_rewrites"`

	// Behavior modifiers
	SkipIfMissing bool `yaml:"skip_if_missing"` // Don't error if target file/symbol not found
	Recursive     bool `yaml:"recursive"`       // Operate recursively on subdirectories

	// Cross-file text fixups
	TextFixups []TextFixup `yaml:"text_fixups"`

	// Private field type assertions (for struct-to-sealed-interface)
	PrivateFieldAssertions *PrivateFieldAssertions `yaml:"private_field_assertions"`
}

// TextFixup is a pattern→replacement applied across .go files in the directory.
type TextFixup struct {
	Pattern   string   `yaml:"pattern"`
	Replace   string   `yaml:"replace"`
	Files     []string `yaml:"files"`      // if empty, applies to all .go files in root dir
	Regex     bool     `yaml:"regex"`      // if true, pattern is a Go regexp
	Recursive bool     `yaml:"recursive"`  // if true, scan all .go files recursively
}

// PrivateFieldAssertions configures type assertion insertion for private
// field access on interface values.
type PrivateFieldAssertions struct {
	ImplName      string   `yaml:"impl_name"`
	VarNames      []string `yaml:"var_names"`
	PrivateFields []string `yaml:"private_fields"`
	Files         []string `yaml:"files"`
}

// Target identifies which file(s) and declaration a step operates on.
type Target struct {
	File      string   `yaml:"file"`
	Files     []string `yaml:"files"`
	Interface string   `yaml:"interface"`
	Struct    string   `yaml:"struct"`
	Type      string   `yaml:"type"`
	Symbol    string   `yaml:"symbol"`
}

// FieldRewrite describes how to transform a struct field.
type FieldRewrite struct {
	Method   string `yaml:"method"`
	Access   string `yaml:"access"`
	Unexport string `yaml:"unexport"`
	Note     string `yaml:"note"`
}

// WrapType describes a single struct-to-interface wrapping for the
// wrap-composite-literal action.
type WrapType struct {
	OldName     string `yaml:"old_name"`
	NewName     string `yaml:"new_name"`
	Constructor string `yaml:"constructor"`
}

// Fixup is a pattern→replacement pair for dependent rewrites.
type Fixup struct {
	Pattern string `yaml:"pattern"`
	Replace string `yaml:"replace"`
}

// LoadInstructions reads and parses a YAML instruction file.
func LoadInstructions(path string) (*InstructionFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load instructions: %w", err)
	}
	var inst InstructionFile
	if err := yaml.Unmarshal(data, &inst); err != nil {
		return nil, fmt.Errorf("parse instructions %s: %w", path, err)
	}
	return &inst, nil
}
