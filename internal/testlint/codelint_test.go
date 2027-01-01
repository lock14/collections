package testlint

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRepoCodeHygiene(t *testing.T) {
	t.Parallel()

	findings, err := CheckCodeDir("../..")
	if err != nil {
		t.Fatalf("CheckCodeDir failed: %v", err)
	}
	for _, f := range findings {
		t.Error(f.String())
	}
}

func TestCheckCodeDir_Rules(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		src      string
		wantRule string
	}{
		{
			name: "clean_generic_type",
			src: `// Package p provides [Box].
package p

import "fmt"

var _ fmt.Stringer = (*Box[int])(nil)

// Box holds a value of type T. See [Box.Get].
type Box[T any] struct {
	Value T
}

// Get returns the value.
func (b *Box[T]) Get() T { return b.Value }

// String formats the box.
func (b *Box[T]) String() string { return "" }
`,
		},
		{
			name: "forbids_sync_import",
			src: `package p
import "sync"
var _ sync.Mutex
`,
			wantRule: "no-concurrency",
		},
		{
			name: "forbids_go_stmt",
			src: `package p
func f() {
	go func() {}()
}
`,
			wantRule: "no-concurrency",
		},
		{
			name: "forbids_any_struct_field",
			src: `package p
type S struct {
	x any
}
`,
			wantRule: "no-any-boxing",
		},
		{
			name: "forbids_empty_interface_param",
			src: `package p
func f(x interface{}) {}
`,
			wantRule: "no-any-boxing",
		},
		{
			name: "forbids_any_conversion",
			src: `package p
func f(x int) bool {
	return any(x) != nil
}
`,
			wantRule: "no-any-boxing",
		},
		{
			name: "forbids_any_slice_literal",
			src: `package p
func f(x int) {
	_ = []any{x}
}
`,
			wantRule: "no-any-boxing",
		},
		{
			name: "forbids_any_map_literal",
			src: `package p
func f() {
	_ = map[string]any{}
}
`,
			wantRule: "no-any-boxing",
		},
		{
			name: "forbids_make_any_slice",
			src: `package p
func f() {
	_ = make([]any, 1)
}
`,
			wantRule: "no-any-boxing",
		},
		{
			name: "forbids_empty_interface_conversion",
			src: `package p
func f(x int) {
	_ = interface{}(x)
}
`,
			wantRule: "no-any-boxing",
		},
		{
			name: "forbids_new_empty_interface",
			src: `package p
func f() {
	_ = new(interface{})
}
`,
			wantRule: "no-any-boxing",
		},
		{
			name: "requires_stringer_assert",
			src: `package p
type S struct{}
func (s *S) String() string { return "" }
`,
			wantRule: "missing-stringer-assert",
		},
		{
			name: "catches_broken_doc_link",
			src: `// Package p mentions [Missing].
package p
`,
			wantRule: "broken-doc-link",
		},
		{
			name: "catches_broken_method_doc_link",
			src: `package p
// S mentions [S.Missing].
type S struct{}
`,
			wantRule: "broken-doc-link",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			pkgDir := filepath.Join(dir, "p")
			if err := os.MkdirAll(pkgDir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(pkgDir, "p.go"), []byte(tc.src), 0o644); err != nil {
				t.Fatal(err)
			}
			findings, err := CheckCodeDir(dir)
			if err != nil {
				t.Fatalf("CheckCodeDir failed: %v", err)
			}
			if tc.wantRule == "" {
				if len(findings) != 0 {
					t.Fatalf("expected no findings, got %v", findings)
				}
				return
			}
			for _, f := range findings {
				if f.Rule == tc.wantRule {
					return
				}
			}
			t.Fatalf("expected rule %q, got %v", tc.wantRule, findings)
		})
	}
}

func TestCheckCodeDir_HardenedRules(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		rel       string
		src       string
		wantCount int
		wantRule  string
	}{
		{
			name:      "root_package_scanned",
			rel:       "root.go",
			src:       "package root\nvar x any\n",
			wantCount: 1,
			wantRule:  "no-any-boxing",
		},
		{
			name:      "internal_non_test_scanned",
			rel:       "internal/other/other.go",
			src:       "package other\nvar x any\n",
			wantCount: 1,
			wantRule:  "no-any-boxing",
		},
		{
			name:      "internal_testlint_skipped",
			rel:       "internal/testlint/skip.go",
			src:       "package testlint\nvar x any\n",
			wantCount: 0,
		},
		{
			name:      "paren_any_expr",
			rel:       "p/p.go",
			src:       "package p\ntype T = *(any)\n",
			wantCount: 1,
			wantRule:  "no-any-boxing",
		},
		{
			name:      "case_clause_any",
			rel:       "p/p.go",
			src:       "package p\nfunc f(x interface{ m() }) {\n\tswitch x.(type) {\n\tcase any:\n\t}\n}\n",
			wantCount: 1,
			wantRule:  "no-any-boxing",
		},
		{
			name:      "embedded_any_in_interface",
			rel:       "p/p.go",
			src:       "package p\ntype I interface{ any }\n",
			wantCount: 1,
			wantRule:  "no-any-boxing",
		},
		{
			name:      "interface_method_signature_any",
			rel:       "p/p.go",
			src:       "package p\ntype I interface{ M(x any) interface{} }\n",
			wantCount: 2,
			wantRule:  "no-any-boxing",
		},
		{
			name:      "single_finding_for_any_call",
			rel:       "p/p.go",
			src:       "package p\nfunc f() { _ = any(1) }\n",
			wantCount: 1,
			wantRule:  "no-any-boxing",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			full := filepath.Join(dir, tc.rel)
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(tc.src), 0o644); err != nil {
				t.Fatal(err)
			}
			findings, err := CheckCodeDir(dir)
			if err != nil {
				t.Fatalf("CheckCodeDir failed: %v", err)
			}
			if len(findings) != tc.wantCount {
				t.Fatalf("got %d findings (%v), want %d", len(findings), findings, tc.wantCount)
			}
			if tc.wantRule != "" && findings[0].Rule != tc.wantRule {
				t.Fatalf("got rule %q, want %q", findings[0].Rule, tc.wantRule)
			}
		})
	}
}
