package testlint

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const modulePath = "github.com/lock14/collections"

// BuildPublicAPI type-checks every public package under root using only the
// Go standard library and returns a canonical sorted listing of exported
// symbols, types, fields, and methods.
func BuildPublicAPI(root string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(absRoot)
	if err != nil {
		return "", err
	}

	fset := token.NewFileSet()
	imp := &localImporter{
		root:     absRoot,
		fset:     fset,
		fallback: importer.Default(),
		cache:    make(map[string]*types.Package),
	}

	var pkgPaths []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if name == "internal" || name == "api" || name == "skills" || strings.HasPrefix(name, ".") {
			continue
		}
		dir := filepath.Join(absRoot, name)
		hasGo, err := dirHasNonTestGo(dir)
		if err != nil {
			return "", err
		}
		if hasGo {
			pkgPaths = append(pkgPaths, modulePath+"/"+name)
		}
	}
	slices.Sort(pkgPaths)

	qual := func(p *types.Package) string {
		if p == nil {
			return ""
		}
		return p.Path()
	}

	var lines []string
	for _, path := range pkgPaths {
		pkg, err := imp.Import(path)
		if err != nil {
			return "", fmt.Errorf("type-check %s: %w", path, err)
		}
		lines = append(lines, collectPkgAPI(pkg, qual)...)
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n") + "\n", nil
}

func dirHasNonTestGo(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			return true, nil
		}
	}
	return false, nil
}

type localImporter struct {
	root     string
	modPath  string
	fset     *token.FileSet
	fallback types.Importer
	cache    map[string]*types.Package
}

func (li *localImporter) Import(path string) (*types.Package, error) {
	if pkg, ok := li.cache[path]; ok {
		return pkg, nil
	}
	baseMod := li.modPath
	if baseMod == "" {
		baseMod = modulePath
	}
	if path != baseMod && !strings.HasPrefix(path, baseMod+"/") {
		pkg, err := li.fallback.Import(path)
		if err != nil {
			return nil, err
		}
		li.cache[path] = pkg
		return pkg, nil
	}

	var dir string
	if path == baseMod {
		dir = li.root
	} else {
		rel := strings.TrimPrefix(path, baseMod+"/")
		dir = filepath.Join(li.root, filepath.FromSlash(rel))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []*ast.File
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(li.fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no Go files in %s", dir)
	}

	cfg := types.Config{Importer: li}
	pkg, err := cfg.Check(path, li.fset, files, nil)
	if err != nil {
		return nil, err
	}
	li.cache[path] = pkg
	return pkg, nil
}

func collectPkgAPI(pkg *types.Package, qual types.Qualifier) []string {
	var lines []string
	prefix := "pkg " + pkg.Path() + ", "
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		if !obj.Exported() {
			continue
		}
		switch o := obj.(type) {
		case *types.Const:
			lines = append(lines, prefix+"const "+name+" "+types.TypeString(o.Type(), qual))
		case *types.Var:
			lines = append(lines, prefix+"var "+name+" "+types.TypeString(o.Type(), qual))
		case *types.Func:
			lines = append(lines, prefix+types.ObjectString(o, qual))
		case *types.TypeName:
			lines = append(lines, formatTypeName(o, qual)...)
		}
	}
	return lines
}

func formatTypeName(tn *types.TypeName, qual types.Qualifier) []string {
	prefix := "pkg " + tn.Pkg().Path() + ", "
	var lines []string
	if tn.IsAlias() {
		lines = append(lines, prefix+"type "+tn.Name()+" = "+types.TypeString(tn.Type(), qual))
		return lines
	}
	named, ok := tn.Type().(*types.Named)
	if !ok {
		lines = append(lines, prefix+types.ObjectString(tn, qual))
		return lines
	}

	tparams := formatTypeParams(named.TypeParams(), qual)
	lines = append(lines, prefix+"type "+tn.Name()+tparams+" "+formatUnderlyingKind(named.Underlying(), qual))

	if st, ok := named.Underlying().(*types.Struct); ok {
		for i := range st.NumFields() {
			f := st.Field(i)
			if !f.Exported() {
				continue
			}
			lines = append(lines, prefix+"type "+tn.Name()+tparams+" struct, "+f.Name()+" "+types.TypeString(f.Type(), qual))
		}
	}

	mset := types.NewMethodSet(types.NewPointer(named))
	for i := range mset.Len() {
		sel := mset.At(i)
		fn, ok := sel.Obj().(*types.Func)
		if !ok || !fn.Exported() {
			continue
		}
		recv := types.TypeString(fn.Type().(*types.Signature).Recv().Type(), qual)
		sig := strings.TrimPrefix(types.TypeString(fn.Type(), qual), "func")
		lines = append(lines, prefix+"method ("+recv+") "+fn.Name()+sig)
	}
	return lines
}

func formatTypeParams(tps *types.TypeParamList, qual types.Qualifier) string {
	if tps == nil || tps.Len() == 0 {
		return ""
	}
	parts := make([]string, tps.Len())
	for i := range tps.Len() {
		tp := tps.At(i)
		parts[i] = tp.Obj().Name() + " " + types.TypeString(tp.Constraint(), qual)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func formatUnderlyingKind(u types.Type, qual types.Qualifier) string {
	switch u.(type) {
	case *types.Struct:
		return "struct"
	case *types.Interface:
		return types.TypeString(u, qual)
	default:
		return types.TypeString(u, qual)
	}
}
