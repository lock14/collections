package testlint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepoTestHygiene(t *testing.T) {
	t.Parallel()

	findings, err := CheckDir("../..")
	if err != nil {
		t.Fatalf("CheckDir failed: %v", err)
	}
	for _, f := range findings {
		t.Error(f.String())
	}
}

func TestCheckDir_Rules(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		filename string
		src      string
		wantRule string
	}{
		{
			name: "clean_file",
			src: `package p
import (
	"fmt"
	"testing"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)
func TestGood(t *testing.T) {
	cases := []struct{ name string; in, want int }{{name: "one", in: 1, want: 1}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.in != tc.want {
				t.Fatalf("got %d want %d", tc.in, tc.want)
			}
		})
	}
	proptest.Check(t, "prop", func(t *rapid.T) {
		x := rapid.Int().Draw(t, "x")
		proptest.Equal(t, "id", x, x)
	})
	proptest.AssertBigO(t, "op", proptest.BigO1, proptest.StandardSizes, func(n int) func(int) {
		return func(iters int) { _ = n + iters }
	})
}
func ExampleGood() {
	fmt.Println("ok")
	// Output: ok
}
`,
			wantRule: "",
		},
		{
			name: "no_assertions",
			src: `package p
import "testing"
func TestSilent(t *testing.T) {
	t.Logf("just logging")
}
`,
			wantRule: "no-assertions",
		},
		{
			name: "discarded_recover_assign",
			src: `package p
import "testing"
func TestSwallow(t *testing.T) {
	defer func() { _ = recover() }()
	t.Log("done")
	t.Fatal("fail")
}
`,
			wantRule: "discarded-recover",
		},
		{
			name: "discarded_recover_bare",
			src: `package p
import "testing"
func TestBareRecover(t *testing.T) {
	defer func() { recover() }()
	t.Fatal("fail")
}
`,
			wantRule: "discarded-recover",
		},
		{
			name: "constant_rapid_check",
			src: `package p
import (
	"testing"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)
func TestConstProp(t *testing.T) {
	proptest.Check(t, "const", func(t *rapid.T) {
		proptest.Equal(t, "x", 1, 1)
	})
}
`,
			wantRule: "constant-rapid-check",
		},
		{
			name: "unused_bigo_size",
			src: `package p
import (
	"testing"
	"github.com/lock14/collections/internal/proptest"
)
func TestBadBigO(t *testing.T) {
	proptest.AssertBigO(t, "op", proptest.BigO1, proptest.StandardSizes, func(_ int) func(int) {
		return func(iters int) { _ = iters }
	})
}
`,
			wantRule: "unused-bigo-size",
		},
		{
			name: "example_missing_output",
			src: `package p
import "fmt"
func ExampleNoOut() {
	fmt.Println("hi")
}
`,
			wantRule: "example-missing-output",
		},
		{
			name: "example_opaque_bare_bool",
			src: `package p
import "fmt"
func ExampleBareBool() {
	fmt.Println(true)
	// Output:
	// true
}
`,
			wantRule: "example-opaque-output",
		},
		{
			name: "example_opaque_multi_bool",
			src: `package p
import "fmt"
func ExampleMultiBool() {
	fmt.Println(true, false)
	// Output:
	// true false
}
`,
			wantRule: "example-opaque-output",
		},
		{
			name: "example_opaque_inline_bool",
			src: `package p
import "fmt"
func ExampleInlineBool() {
	fmt.Println(true)
	// Output: true
}
`,
			wantRule: "example-opaque-output",
		},
		{
			name: "example_opaque_unlabeled_multi_bool",
			src: `package p
import "fmt"
func ExampleUnlabeledMultiBool() {
	fmt.Println(true, false, 2)
	// Output:
	// true false 2
}
`,
			wantRule: "example-opaque-output",
		},
		{
			name: "example_opaque_raw_comparison",
			src: `package p
import "fmt"
func ExampleRawCmp() {
	x := 3
	fmt.Println(x > 0)
	// Output:
	// true
}
`,
			wantRule: "example-opaque-output",
		},
		{
			name: "example_labeled_bool_allowed",
			src: `package p
import "fmt"
func ExampleLabeledBool() {
	fmt.Println("has apple:", true)
	// Output:
	// has apple: true
}
`,
			wantRule: "",
		},
		{
			name: "example_opaque_comma_ok_unlabeled",
			src: `package p
import "fmt"
func ExampleCommaOK() {
	fmt.Println(10, true)
	// Output:
	// 10 true
}
`,
			wantRule: "example-opaque-output",
		},
		{
			name: "example_opaque_bare_scalar",
			src: `package p
import "fmt"
func ExampleBareScalar() {
	fmt.Println(2)
	// Output:
	// 2
}
`,
			wantRule: "example-opaque-output",
		},
		{
			name: "example_opaque_bool_plus_scalar",
			src: `package p
import "fmt"
func ExampleBoolScalar() {
	fmt.Println(false, 2)
	// Output:
	// false 2
}
`,
			wantRule: "example-opaque-output",
		},
		{
			name: "example_labeled_comma_ok_allowed",
			src: `package p
import "fmt"
func ExampleCommaOKLabeled() {
	fmt.Println("value=10 ok=true")
	// Output:
	// value=10 ok=true
}
`,
			wantRule: "",
		},
		{
			name: "example_structured_map_allowed",
			src: `package p
import "fmt"
func ExampleMapOut() {
	fmt.Println("map[a:1 b:2]")
	// Output:
	// map[a:1 b:2]
}
`,
			wantRule: "",
		},
		{
			name: "example_header_labeled_sequence_allowed",
			src: `package p
import "fmt"
func ExampleHeaderSeq() {
	fmt.Println("Front: 10 Back: 30\n30\n20\n10")
	// Output:
	// Front: 10 Back: 30
	// 30
	// 20
	// 10
}
`,
			wantRule: "",
		},
		{
			name: "unused_table_field",
			src: `package p
import "testing"
func TestUnusedField(t *testing.T) {
	cases := []struct {
		name string
		want int
	}{{name: "a", want: 42}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "" {
				t.Fatal("empty")
			}
		})
	}
}
`,
			wantRule: "unused-table-field",
		},
		{
			name: "ignore_with_reason_suppresses",
			src: `package p
import "testing"
// testlint:ignore no-assertions: intentional smoke stub
func TestIgnored(t *testing.T) {
	t.Log("ok")
}
`,
			wantRule: "",
		},
		{
			name: "ignore_without_reason_fails",
			src: `package p
import "testing"
// testlint:ignore no-assertions
func TestBadIgnore(t *testing.T) {
	t.Log("ok")
}
`,
			wantRule: "invalid-ignore",
		},
		{
			name: "fuzz_early_return_before_assert",
			src: `package p
import "testing"
func FuzzBad(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		for _, b := range data {
			if b == 0 {
				return
			}
		}
		if len(data) < 0 {
			t.Fatal("unreachable")
		}
	})
}
`,
			wantRule: "fuzz-early-return-before-assert",
		},
		{
			name:     "unguarded_ok_if_in_prop",
			filename: "prop_test.go",
			src: `package p
import (
	"testing"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)
func probe() (int, bool) { return 1, false }
func TestBadOk(t *testing.T) {
	proptest.Check(t, "x", func(t *rapid.T) {
		_ = rapid.Int().Draw(t, "n")
		if v, ok := probe(); ok {
			proptest.Equal(t, "v", v, 1)
		}
	})
}
`,
			wantRule: "unguarded-ok-if-in-prop",
		},
		{
			name: "loop_only_order_assert",
			src: `package p
import (
	"slices"
	"testing"
)
func TestLoopOnly(t *testing.T) {
	got := slices.Collect(slices.Values([]int{1, 2}))
	for i := 1; i < len(got); i++ {
		if got[i-1] >= got[i] {
			t.Fatal("unsorted")
		}
	}
}
`,
			wantRule: "loop-only-order-assert",
		},
		{
			name: "slice_len_after_variadic",
			src: `package p
import "testing"
func consume(opts ...int) {}
func TestVariadicLen(t *testing.T) {
	opts := []int{1}
	consume(opts...)
	if len(opts) != 1 {
		t.Fatal("changed")
	}
}
`,
			wantRule: "slice-len-after-variadic",
		},
		{
			name: "unchecked_map_lookup_in_assert",
			src: `package p
import (
	"testing"
	"github.com/lock14/collections/internal/proptest"
	"pgregory.net/rapid"
)
func TestUncheckedMap(t *testing.T) {
	seen1 := map[int]int{1: 0}
	seen2 := make(map[int]int)
	proptest.Check(t, "x", func(t *rapid.T) {
		_ = rapid.Int().Draw(t, "n")
		for k, v := range seen1 {
			proptest.Equal(t, "val", seen2[k], v)
		}
	})
}
`,
			wantRule: "unchecked-map-lookup-in-assert",
		},
		{
			name:     "raw_peak_guard_in_workload",
			filename: "internal/workload/mem_test.go",
			src: `package workload_test
import "testing"
func TestPeak(t *testing.T) {
	var peak, retained uint64
	if peak > 0 && retained > peak {
		t.Fatal("leaked")
	}
}
`,
			wantRule: "raw-peak-guard",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			fname := tc.filename
			if fname == "" {
				fname = "sample_test.go"
			}
			full := filepath.Join(dir, fname)
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatalf("MkdirAll: %v", err)
			}
			if err := os.WriteFile(full, []byte(tc.src), 0o600); err != nil {
				t.Fatalf("WriteFile: %v", err)
			}
			findings, err := CheckDir(dir)
			if err != nil {
				t.Fatalf("CheckDir: %v", err)
			}
			if tc.wantRule == "" {
				if len(findings) != 0 {
					t.Fatalf("expected 0 findings, got %v", findings)
				}
				return
			}
			for _, f := range findings {
				if f.Rule == tc.wantRule {
					return
				}
			}
			var rules []string
			for _, f := range findings {
				rules = append(rules, f.Rule)
			}
			t.Fatalf("expected rule %q, got [%s]", tc.wantRule, strings.Join(rules, ", "))
		})
	}
}

func TestCheckDir_ExampleCoverage(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		files    map[string]string
		wantRule string
	}{
		{
			name: "missing_func_example",
			files: map[string]string{
				"go.mod": "module example.com/testroot\n\ngo 1.24.0\n",
				"pkg/pkg.go": `package pkg
func New() int { return 0 }
`,
			},
			wantRule: "example-coverage",
		},
		{
			name: "missing_method_example",
			files: map[string]string{
				"go.mod": "module example.com/testroot\n\ngo 1.24.0\n",
				"pkg/pkg.go": `package pkg
type Set[T any] struct{}
func (s *Set[T]) Add(T) {}
`,
			},
			wantRule: "example-coverage",
		},
		{
			name: "generic_scenario_covers_all_symbols",
			files: map[string]string{
				"go.mod": "module example.com/testroot\n\ngo 1.24.0\n",
				"pkg/pkg.go": `package pkg
type Option func(*int)
func WithCapacity(n int) Option { return func(c *int) { *c = n } }
type Set[T any] struct{ items []T }
func New[T any](opts ...Option) *Set[T] {
	var c int
	for _, o := range opts { o(&c) }
	return &Set[T]{}
}
func (s *Set[T]) Add(v T) { s.items = append(s.items, v) }
func (s *Set[T]) Len() int { return len(s.items) }
`,
				"pkg/example_test.go": `package pkg_test
import (
	"fmt"
	"example.com/testroot/pkg"
)
func ExampleSet_workflow() {
	s := pkg.New[string](pkg.WithCapacity(8))
	s.Add("alpha")
	fmt.Printf("len=%d\n", s.Len())
	// Output:
	// len=1
}
`,
			},
			wantRule: "",
		},
		{
			name: "test_call_does_not_count_as_example",
			files: map[string]string{
				"go.mod": "module example.com/testroot\n\ngo 1.24.0\n",
				"pkg/pkg.go": `package pkg
type Set struct{}
func (s *Set) Add(int) {}
`,
				"pkg/pkg_test.go": `package pkg_test
import (
	"testing"
	"example.com/testroot/pkg"
)
func TestAdd(t *testing.T) {
	var s pkg.Set
	s.Add(1)
	if false { t.Fatal("unreachable") }
}
`,
			},
			wantRule: "example-coverage",
		},
		{
			name: "same_method_name_on_other_type_does_not_count",
			files: map[string]string{
				"go.mod": "module example.com/testroot\n\ngo 1.24.0\n",
				"pkg/pkg.go": `package pkg
type Set struct{}
func (s *Set) Add(int) {}
type Other struct{}
func (o *Other) Add(int) {}
`,
				"pkg/example_test.go": `package pkg_test
import (
	"fmt"
	"example.com/testroot/pkg"
)
func ExampleOther() {
	var o pkg.Other
	o.Add(1)
	fmt.Println("status: ok")
	// Output:
	// status: ok
}
`,
			},
			wantRule: "example-coverage",
		},
		{
			name: "blank_discard_func_and_method_do_not_count",
			files: map[string]string{
				"go.mod": "module example.com/testroot\n\ngo 1.24.0\n",
				"pkg/pkg.go": `package pkg
type Set struct{}
func New() *Set { return &Set{} }
func (s *Set) Add(int) {}
`,
				"pkg/example_test.go": `package pkg_test
import (
	"fmt"
	"example.com/testroot/pkg"
)
func ExampleDiscard() {
	var s pkg.Set
	_ = pkg.New
	_ = s.Add
	_ = func() { s.Add(1) }
	fmt.Println("status: ok")
	// Output:
	// status: ok
}
`,
			},
			wantRule: "example-coverage",
		},
		{
			name: "blank_discard_of_actual_call_and_method_value_count",
			files: map[string]string{
				"go.mod": "module example.com/testroot\n\ngo 1.24.0\n",
				"pkg/pkg.go": `package pkg
type Set struct{}
func New() *Set { return &Set{} }
func (s *Set) Add(int) {}
`,
				"pkg/example_test.go": `package pkg_test
import (
	"fmt"
	"example.com/testroot/pkg"
)
func ExampleCallAndMethodValue() {
	apply := func(fn func(int)) { fn(1) }
	_ = pkg.New()
	s := pkg.New()
	apply(s.Add)
	fmt.Println("status: ok")
	// Output:
	// status: ok
}
`,
			},
			wantRule: "",
		},
		{
			name: "ignore_comment_scoped_to_file",
			files: map[string]string{
				"go.mod": "module example.com/testroot\n\ngo 1.24.0\n",
				"pkg/a.go": `package pkg

// testlint:ignore example-coverage: ok
func A() {}
`,
				"pkg/b.go": `package pkg


func B() {}
`,
			},
			wantRule: "example-coverage",
		},
		{
			name: "promoted_embedded_method_required",
			files: map[string]string{
				"go.mod": "module example.com/testroot\n\ngo 1.24.0\n",
				"pkg/pkg.go": `package pkg
type base struct{}
func (b *base) Ping() {}
type Client struct{ base }
`,
			},
			wantRule: "example-coverage",
		},
		{
			name: "ignore_comment_suppresses_symbol",
			files: map[string]string{
				"go.mod": "module example.com/testroot\n\ngo 1.24.0\n",
				"pkg/pkg.go": `package pkg
// testlint:ignore example-coverage: internal hook
func Helper() {}
`,
			},
			wantRule: "",
		},
		{
			name: "skips_internal_packages",
			files: map[string]string{
				"internal/helper/helper.go": `package helper
func Do() {}
`,
			},
			wantRule: "",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			for rel, src := range tc.files {
				full := filepath.Join(dir, rel)
				if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
					t.Fatalf("MkdirAll: %v", err)
				}
				if err := os.WriteFile(full, []byte(src), 0o600); err != nil {
					t.Fatalf("WriteFile: %v", err)
				}
			}
			findings, err := CheckDir(dir)
			if err != nil {
				t.Fatalf("CheckDir: %v", err)
			}
			if tc.wantRule == "" {
				if len(findings) != 0 {
					t.Fatalf("expected 0 findings, got %v", findings)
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

func TestCheckDir_HardenedRules(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		rel      string
		src      string
		wantRule string
	}{
		{
			name:     "block_comment_ignore_rejected",
			rel:      "p/p_test.go",
			src:      "package p\nimport \"testing\"\n/* testlint:ignore no-assertions: nope */\nfunc TestEmpty(t *testing.T) {}\n",
			wantRule: "no-assertions",
		},
		{
			name:     "empty_subtest_fails_no_assertions",
			rel:      "p/p_test.go",
			src:      "package p\nimport \"testing\"\nfunc TestEmptySub(t *testing.T) { t.Run(\"sub\", func(t *testing.T) {}) }\n",
			wantRule: "no-assertions",
		},
		{
			name:     "bare_skip_fails_no_assertions",
			rel:      "p/p_test.go",
			src:      "package p\nimport \"testing\"\nfunc TestSkipOnly(t *testing.T) { t.Skip(\"skip\") }\n",
			wantRule: "no-assertions",
		},
		{
			name:     "proptest_collect_only_fails_no_assertions",
			rel:      "p/p_test.go",
			src:      "package p\nimport (\n\t\"testing\"\n\t\"github.com/lock14/collections/internal/proptest\"\n)\nfunc TestObsOnly(t *testing.T) { _ = proptest.CollectSeq[int](nil) }\n",
			wantRule: "no-assertions",
		},
		{
			name:     "nested_fuzz_early_return",
			rel:      "p/p_test.go",
			src:      "package p\nimport \"testing\"\nfunc FuzzNested(f *testing.F) {\n\tf.Fuzz(func(t *testing.T, n int) {\n\t\tif n > 0 {\n\t\t\tfor range n {\n\t\t\t\treturn\n\t\t\t}\n\t\t}\n\t\tt.Fatal(\"post\")\n\t})\n}\n",
			wantRule: "fuzz-early-return-before-assert",
		},
		{
			name:     "reversed_zero_lt_peak_guard",
			rel:      "workload/mem_test.go",
			src:      "package workload\nimport \"testing\"\nfunc TestMem(t *testing.T) {\n\tpeak := 1\n\tif 0 < peak {\n\t\tt.Log(peak)\n\t}\n}\n",
			wantRule: "raw-peak-guard",
		},
		{
			name:     "same_multiset_only_fails_no_assertions",
			rel:      "p/p_test.go",
			src:      "package p\nimport (\n\t\"testing\"\n\t\"github.com/lock14/collections/internal/proptest\"\n)\nfunc TestPred(t *testing.T) { _ = proptest.SameMultiset([]int(nil), nil) }\n",
			wantRule: "no-assertions",
		},
		{
			name:     "unrelated_len_does_not_mask_loop",
			rel:      "p/p_test.go",
			src:      "package p\nimport (\n\t\"slices\"\n\t\"testing\"\n)\ntype box struct{}\nfunc (box) Len() int { return 0 }\nfunc TestOrder(t *testing.T) {\n\tvar b box\n\tgot := slices.Collect(slices.Values([]int{1, 2}))\n\tif b.Len() != 2 {\n\t\tt.Fatal(\"bad\")\n\t}\n\tfor i := 1; i < len(got); i++ {\n\t\tif got[i] < got[i-1] {\n\t\t\tt.Fatal(\"unsorted\")\n\t\t}\n\t}\n}\n",
			wantRule: "loop-only-order-assert",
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
			if err := os.WriteFile(full, []byte(tc.src), 0o600); err != nil {
				t.Fatal(err)
			}
			findings, err := CheckDir(dir)
			if err != nil {
				t.Fatalf("CheckDir: %v", err)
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

func TestCheckDir_HardenedRules_NoFindings(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		rel  string
		src  string
	}{
		{
			name: "proptest_slice_equal_marks_len_checked",
			rel:  "p/p_test.go",
			src:  "package p\nimport (\n\t\"slices\"\n\t\"testing\"\n\t\"github.com/lock14/collections/internal/proptest\"\n)\nfunc TestOrder(t *testing.T) {\n\tgot := slices.Collect(slices.Values([]int{1, 2}))\n\tproptest.SliceEqual(t, \"got\", got, []int{1, 2})\n\tfor i := 1; i < len(got); i++ {\n\t\tif got[i] < got[i-1] {\n\t\t\tt.Fatal(\"unsorted\")\n\t\t}\n\t}\n}\n",
		},
		{
			name: "proptest_equal_marks_len_checked",
			rel:  "p/p_test.go",
			src:  "package p\nimport (\n\t\"slices\"\n\t\"testing\"\n\t\"github.com/lock14/collections/internal/proptest\"\n)\nfunc TestOrder(t *testing.T) {\n\tgot := slices.Collect(slices.Values([]int{1, 2}))\n\tproptest.Equal(t, \"got\", len(got), 2)\n\tfor i := 1; i < len(got); i++ {\n\t\tif got[i] < got[i-1] {\n\t\t\tt.Fatal(\"unsorted\")\n\t\t}\n\t}\n}\n",
		},
		{
			name: "if_len_assert_marks_len_checked",
			rel:  "p/p_test.go",
			src:  "package p\nimport (\n\t\"slices\"\n\t\"testing\"\n)\nfunc TestOrder(t *testing.T) {\n\tgot := slices.Collect(slices.Values([]int{1, 2}))\n\tif len(got) != 2 {\n\t\tt.Fatal(\"bad\")\n\t}\n\tfor i := 1; i < len(got); i++ {\n\t\tif got[i] < got[i-1] {\n\t\t\tt.Fatal(\"unsorted\")\n\t\t}\n\t}\n}\n",
		},
		{
			name: "proptest_witness_after_fuzz_loop_not_assert",
			rel:  "p/p_test.go",
			src:  "package p\nimport (\n\t\"testing\"\n\t\"github.com/lock14/collections/internal/proptest\"\n)\nfunc FuzzObs(f *testing.F) {\n\tf.Fuzz(func(t *testing.T, n int) {\n\t\tfor range n {\n\t\t\treturn\n\t\t}\n\t\t_ = proptest.NewWitness(t, \"a\")\n\t})\n}\n",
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
			if err := os.WriteFile(full, []byte(tc.src), 0o600); err != nil {
				t.Fatal(err)
			}
			findings, err := CheckDir(dir)
			if err != nil {
				t.Fatalf("CheckDir: %v", err)
			}
			if len(findings) != 0 {
				t.Fatalf("expected 0 findings, got %v", findings)
			}
		})
	}
}

func TestCheckDir_FuzzPostAssertHelpers(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		post string
	}{
		{"proptest_equal", "proptest.Equal(t, \"x\", 1, 1)"},
		{"panic", "panic(\"boom\")"},
		{"assert_helper", "assertOK()"},
		{"check_helper", "checkOK()"},
		{"verify_helper", "verifyOK()"},
		{"must_helper", "mustOK()"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			src := "package p\nimport (\n\t\"testing\"\n\t\"github.com/lock14/collections/internal/proptest\"\n)\nfunc assertOK() {}\nfunc checkOK() {}\nfunc verifyOK() {}\nfunc mustOK() {}\nfunc FuzzH(f *testing.F) {\n\tf.Fuzz(func(t *testing.T, n int) {\n\t\tfor range n {\n\t\t\treturn\n\t\t}\n\t\t" + tc.post + "\n\t})\n}\n"
			dir := t.TempDir()
			full := filepath.Join(dir, "p/p_test.go")
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
			findings, err := CheckDir(dir)
			if err != nil {
				t.Fatalf("CheckDir: %v", err)
			}
			for _, f := range findings {
				if f.Rule == "fuzz-early-return-before-assert" {
					return
				}
			}
			t.Fatalf("expected fuzz-early-return-before-assert for %s, got %v", tc.name, findings)
		})
	}
}
