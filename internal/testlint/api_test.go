package testlint

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPublicAPIGolden(t *testing.T) {
	t.Parallel()

	got, err := BuildPublicAPI("../..")
	if err != nil {
		t.Fatalf("BuildPublicAPI failed: %v", err)
	}

	goldenPath := filepath.Join("..", "..", "api", "api.txt")
	if os.Getenv("UPDATE_API_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
			t.Fatalf("mkdir api dir: %v", err)
		}
		if err := os.WriteFile(goldenPath, []byte(got), 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
		return
	}

	wantBytes, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden %s: %v (run UPDATE_API_GOLDEN=1 go test ./internal/testlint -run TestPublicAPIGolden)", goldenPath, err)
	}
	want := string(wantBytes)
	if got == want {
		return
	}

	gotLines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	wantLines := strings.Split(strings.TrimSuffix(want, "\n"), "\n")
	wantSet := make(map[string]bool, len(wantLines))
	for _, l := range wantLines {
		wantSet[l] = true
	}
	gotSet := make(map[string]bool, len(gotLines))
	for _, l := range gotLines {
		gotSet[l] = true
	}

	var added, removed []string
	for _, l := range gotLines {
		if !wantSet[l] {
			added = append(added, l)
		}
	}
	for _, l := range wantLines {
		if !gotSet[l] {
			removed = append(removed, l)
		}
	}
	slices.Sort(added)
	slices.Sort(removed)

	var b strings.Builder
	b.WriteString("public API does not match api/api.txt\n")
	for i, l := range removed {
		if i >= 15 {
			b.WriteString("  ... (more removed lines)\n")
			break
		}
		b.WriteString("- " + l + "\n")
	}
	for i, l := range added {
		if i >= 15 {
			b.WriteString("  ... (more added lines)\n")
			break
		}
		b.WriteString("+ " + l + "\n")
	}
	b.WriteString("If intentional, run: UPDATE_API_GOLDEN=1 go test ./internal/testlint -run TestPublicAPIGolden")
	t.Fatal(b.String())
}

func TestBuildPublicAPI_IncludesInterfaceDetails(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/apitest\n\ngo 1.24.0\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	pkgDir := filepath.Join(tmp, "sample")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatalf("mkdir sample: %v", err)
	}
	src := `package sample

type Num interface {
	~int | ~float64
}

type Reader interface {
	ReadItem(id int) (string, bool)
}
`
	if err := os.WriteFile(filepath.Join(pkgDir, "sample.go"), []byte(src), 0o644); err != nil {
		t.Fatalf("write sample.go: %v", err)
	}
	got, err := BuildPublicAPI(tmp)
	if err != nil {
		t.Fatalf("BuildPublicAPI: %v", err)
	}
	if !strings.Contains(got, "interface{~int | ~float64}") {
		t.Fatalf("missing union constraint in API output:\n%s", got)
	}
	if !strings.Contains(got, "ReadItem(id int) (string, bool)") {
		t.Fatalf("missing interface method in API output:\n%s", got)
	}
}
