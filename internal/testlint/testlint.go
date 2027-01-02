package testlint

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Finding describes a single test-hygiene rule violation.
type Finding struct {
	File    string
	Line    int
	Rule    string
	Message string
}

// String formats f as a compiler-style diagnostic line.
func (f Finding) String() string {
	return fmt.Sprintf("%s:%d: [%s] %s", f.File, f.Line, f.Rule, f.Message)
}

type ignoreEntry struct {
	file   string
	line   int
	rule   string
	reason string
}

// CheckDir scans all Go files under root (skipping testdata and hidden
// directories such as .git and .jj) and returns every test-hygiene violation,
// including exported constructors, functions, and methods in non-internal
// packages that are never exercised in any Example* function.
func CheckDir(root string) ([]Finding, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	var findings []Finding

	pkgs := make(map[string]*pkgExampleInfo)

	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != absRoot && (strings.HasPrefix(name, ".") || name == "testdata" || name == "api" || name == "skills") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		file, parseErr := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if parseErr != nil {
			return parseErr
		}
		rel := path
		if r, rErr := filepath.Rel(absRoot, path); rErr == nil {
			rel = filepath.ToSlash(r)
		}
		if strings.HasSuffix(d.Name(), "_test.go") {
			findings = append(findings, checkFile(fset, rel, file)...)
		}
		pkgDir := filepath.ToSlash(filepath.Dir(rel))
		if pkgDir == "internal" || strings.HasPrefix(pkgDir, "internal/") {
			return nil
		}
		info := pkgs[pkgDir]
		if info == nil {
			info = &pkgExampleInfo{
				dir: filepath.Dir(path),
			}
			pkgs[pkgDir] = info
		}
		if strings.HasSuffix(d.Name(), "_test.go") {
			if fileHasExample(file) {
				info.exampleFiles = append(info.exampleFiles, file)
			}
			return nil
		}
		info.srcFiles = append(info.srcFiles, file)
		info.srcRels = append(info.srcRels, rel)
		var ignoreFindings []Finding
		ignores := parseIgnores(fset, file.Comments, rel, &ignoreFindings)
		findings = append(findings, ignoreFindings...)
		for _, ig := range ignores {
			if ig.rule == "example-coverage" {
				info.ignores = append(info.ignores, ig)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	covFindings, err := checkExampleCoverage(absRoot, fset, pkgs)
	if err != nil {
		return nil, err
	}
	return append(findings, covFindings...), nil
}

type pkgExampleInfo struct {
	dir          string
	srcFiles     []*ast.File
	srcRels      []string
	exampleFiles []*ast.File
	ignores      []ignoreEntry
}

func fileHasExample(file *ast.File) bool {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Example") && fn.Body != nil {
			return true
		}
	}
	return false
}

func detectModulePath(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "example.com/testroot"
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	return "example.com/testroot"
}

func checkExampleCoverage(root string, fset *token.FileSet, pkgs map[string]*pkgExampleInfo) ([]Finding, error) {
	modPath := detectModulePath(root)
	imp := &localImporter{
		root:     root,
		modPath:  modPath,
		fset:     fset,
		fallback: importer.Default(),
		cache:    make(map[string]*types.Package),
	}

	var findings []Finding
	for pkgDir, info := range pkgs {
		if len(info.srcFiles) == 0 {
			continue
		}
		pkgPath := modPath
		if pkgDir != "." {
			pkgPath = modPath + "/" + pkgDir
		}
		pkgName := info.srcFiles[0].Name.Name
		var inPkgExamples, extPkgExamples []*ast.File
		for _, ef := range info.exampleFiles {
			if ef.Name.Name == pkgName+"_test" {
				extPkgExamples = append(extPkgExamples, ef)
			} else {
				inPkgExamples = append(inPkgExamples, ef)
			}
		}

		// Type-check source files (plus any in-package example files) so
		// example references resolve to the declared *types.Func origins.
		allInPkg := make([]*ast.File, 0, len(info.srcFiles)+len(inPkgExamples))
		allInPkg = append(allInPkg, info.srcFiles...)
		allInPkg = append(allInPkg, inPkgExamples...)
		inInfo := &types.Info{
			Uses:       make(map[*ast.Ident]types.Object),
			Selections: make(map[*ast.SelectorExpr]*types.Selection),
		}
		cfg := types.Config{Importer: imp}
		pkg, err := cfg.Check(pkgPath, fset, allInPkg, inInfo)
		if err != nil {
			return nil, fmt.Errorf("type-check %s: %w", pkgPath, err)
		}
		imp.cache[pkgPath] = pkg

		covered := make(map[*types.Func]bool)
		markExampleCalls(inPkgExamples, inInfo, covered)

		if len(extPkgExamples) > 0 {
			extInfo := &types.Info{
				Uses:       make(map[*ast.Ident]types.Object),
				Selections: make(map[*ast.SelectorExpr]*types.Selection),
			}
			if _, err := cfg.Check(pkgPath+"_test", fset, extPkgExamples, extInfo); err != nil {
				return nil, fmt.Errorf("type-check %s_test: %w", pkgPath, err)
			}
			markExampleCalls(extPkgExamples, extInfo, covered)
		}

		scope := pkg.Scope()
		for _, name := range scope.Names() {
			obj := scope.Lookup(name)
			if !obj.Exported() {
				continue
			}
			findings = append(findings, checkPkgExportedObj(root, fset, info.ignores, obj, covered)...)
		}
	}
	return findings, nil
}

func checkPkgExportedObj(
	root string,
	fset *token.FileSet,
	ignores []ignoreEntry,
	obj types.Object,
	covered map[*types.Func]bool,
) []Finding {
	var findings []Finding
	switch o := obj.(type) {
	case *types.Func:
		rel := relPos(root, fset, o.Pos())
		line := fset.Position(o.Pos()).Line
		if !covered[o.Origin()] && !symIgnored(ignores, rel, line) {
			findings = append(findings, Finding{
				File:    rel,
				Line:    line,
				Rule:    "example-coverage",
				Message: fmt.Sprintf("exported symbol %s is never exercised in any Example* function", o.Name()),
			})
		}
	case *types.TypeName:
		if o.IsAlias() {
			return nil
		}
		named, ok := o.Type().(*types.Named)
		if !ok {
			return nil
		}
		mset := types.NewMethodSet(types.NewPointer(named))
		for i := range mset.Len() {
			m, ok := mset.At(i).Obj().(*types.Func)
			if !ok || !m.Exported() {
				continue
			}
			rel := relPos(root, fset, m.Pos())
			line := fset.Position(m.Pos()).Line
			if !covered[m.Origin()] && !symIgnored(ignores, rel, line) {
				findings = append(findings, Finding{
					File:    rel,
					Line:    line,
					Rule:    "example-coverage",
					Message: fmt.Sprintf("exported symbol %s.%s is never exercised in any Example* function", o.Name(), m.Name()),
				})
			}
		}
	}
	return findings
}

func relPos(root string, fset *token.FileSet, pos token.Pos) string {
	p := fset.Position(pos).Filename
	if r, err := filepath.Rel(root, p); err == nil {
		return filepath.ToSlash(r)
	}
	return filepath.ToSlash(p)
}

func markExampleCalls(files []*ast.File, info *types.Info, covered map[*types.Func]bool) {
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Example") || fn.Body == nil {
				continue
			}
			skipped := make(map[ast.Node]bool)
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if skipped[n] {
					return false
				}
				switch node := n.(type) {
				case *ast.AssignStmt:
					for i, rhs := range node.Rhs {
						if i < len(node.Lhs) {
							if id, ok := node.Lhs[i].(*ast.Ident); ok && id.Name == "_" && !exprContainsCall(rhs) {
								skipped[rhs] = true
							}
						}
					}
				case *ast.Ident:
					if fnObj, ok := info.Uses[node].(*types.Func); ok {
						covered[fnObj.Origin()] = true
					}
				case *ast.SelectorExpr:
					if sel, ok := info.Selections[node]; ok {
						if fnObj, ok := sel.Obj().(*types.Func); ok {
							covered[fnObj.Origin()] = true
						}
					}
				}
				return true
			})
		}
	}
}

func exprContainsCall(expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}
		if _, isCall := n.(*ast.CallExpr); isCall {
			found = true
			return false
		}
		return true
	})
	return found
}

func symIgnored(ignores []ignoreEntry, file string, line int) bool {
	for _, ig := range ignores {
		if ig.file == file && (ig.line == line || ig.line == line-1) {
			return true
		}
	}
	return false
}

func receiverTypeName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.StarExpr:
		return receiverTypeName(e.X)
	case *ast.IndexExpr:
		return receiverTypeName(e.X)
	case *ast.IndexListExpr:
		return receiverTypeName(e.X)
	case *ast.Ident:
		return e.Name
	default:
		return ""
	}
}

func checkFile(fset *token.FileSet, rel string, file *ast.File) []Finding {
	var findings []Finding
	ignores := parseIgnores(fset, file.Comments, rel, &findings)

	isIgnored := func(line int, rule string) bool {
		for _, ig := range ignores {
			if ig.rule == rule && (ig.line == line || ig.line == line-1) {
				return true
			}
		}
		return false
	}

	addFinding := func(pos token.Pos, rule, msg string) {
		line := fset.Position(pos).Line
		if isIgnored(line, rule) {
			return
		}
		findings = append(findings, Finding{
			File:    rel,
			Line:    line,
			Rule:    rule,
			Message: msg,
		})
	}

	// Collect same-file helper bodies so transitive assertions and rapid draws
	// are recognized without false positives.
	helpers := make(map[string]*ast.BlockStmt)
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil {
			continue
		}
		helpers[fn.Name.Name] = fn.Body
	}

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		name := fn.Name.Name

		if strings.HasPrefix(name, "Example") {
			lines, hasOut := exampleOutputLines(fset, fn, file.Comments)
			if !hasOut {
				addFinding(fn.Pos(), "example-missing-output", fmt.Sprintf("%s is missing a // Output: or // Unordered output: comment", name))
			} else {
				checkExampleOpaqueOutput(fn, lines, addFinding)
			}
			continue
		}

		if strings.HasPrefix(name, "Test") && name != "TestMain" {
			if !bodyHasAssertion(fn.Body, helpers, make(map[string]bool)) {
				addFinding(fn.Pos(), "no-assertions", fmt.Sprintf("%s has no assertion, subtest, or failure call", name))
			}
			checkUnusedTableFields(fn, addFinding)
		}

		checkDiscardedRecover(fn.Body, addFinding)
		checkConstantRapidCheck(fn.Body, helpers, addFinding)
		checkUnusedBigOSize(fn.Body, addFinding)
		checkFuzzEarlyReturnBeforeAssert(fn.Body, addFinding)
		checkLoopOnlyOrderAssert(fn.Body, addFinding)
		checkSliceLenAfterVariadic(fn.Body, addFinding)
		checkUncheckedMapLookupInAssert(fn.Body, addFinding)
		if strings.HasSuffix(rel, "prop_test.go") {
			checkUnguardedOkIfInProp(fn.Body, addFinding)
		}
		if (strings.HasPrefix(rel, "internal/workload/") || filepath.Base(filepath.Dir(rel)) == "workload") && name != "assertMemoryReclaimed" {
			checkRawPeakGuard(fn.Body, addFinding)
		}
	}

	return findings
}

func parseIgnores(fset *token.FileSet, groups []*ast.CommentGroup, rel string, findings *[]Finding) []ignoreEntry {
	var out []ignoreEntry
	const prefix = "testlint:ignore"
	for _, cg := range groups {
		for _, c := range cg.List {
			if !strings.HasPrefix(c.Text, "//") {
				continue
			}
			text := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
			if !strings.HasPrefix(text, prefix) {
				continue
			}
			line := fset.Position(c.Pos()).Line
			rest := strings.TrimSpace(strings.TrimPrefix(text, prefix))
			rule, reason, ok := strings.Cut(rest, ":")
			rule = strings.TrimSpace(rule)
			reason = strings.TrimSpace(reason)
			if !ok || rule == "" || reason == "" {
				*findings = append(*findings, Finding{
					File:    rel,
					Line:    line,
					Rule:    "invalid-ignore",
					Message: "testlint:ignore must specify '<rule>: <reason>'",
				})
				continue
			}
			out = append(out, ignoreEntry{file: rel, line: line, rule: rule, reason: reason})
		}
	}
	return out
}

type exampleOutputLine struct {
	pos  token.Pos
	text string
}

func exampleOutputLines(fset *token.FileSet, fn *ast.FuncDecl, groups []*ast.CommentGroup) ([]exampleOutputLine, bool) {
	start := fset.Position(fn.Body.Lbrace).Offset
	end := fset.Position(fn.Body.Rbrace).Offset
	for _, cg := range groups {
		for i, c := range cg.List {
			off := fset.Position(c.Pos()).Offset
			if off < start || off > end {
				continue
			}
			txt := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
			lower := strings.ToLower(txt)
			var inline string
			switch {
			case strings.HasPrefix(lower, "output:"):
				inline = strings.TrimSpace(txt[len("output:"):])
			case strings.HasPrefix(lower, "unordered output:"):
				inline = strings.TrimSpace(txt[len("unordered output:"):])
			default:
				continue
			}
			var lines []exampleOutputLine
			if inline != "" {
				lines = append(lines, exampleOutputLine{pos: c.Pos(), text: inline})
			}
			for _, next := range cg.List[i+1:] {
				nOff := fset.Position(next.Pos()).Offset
				if nOff > end {
					break
				}
				lineText := strings.TrimSpace(strings.TrimPrefix(next.Text, "//"))
				if lineText != "" {
					lines = append(lines, exampleOutputLine{pos: next.Pos(), text: lineText})
				}
			}
			return lines, true
		}
	}
	return nil, false
}

func checkExampleOpaqueOutput(fn *ast.FuncDecl, lines []exampleOutputLine, addFinding func(token.Pos, string, string)) {
	checkExampleOpaqueLines(fn.Name.Name, lines, addFinding)
	checkExampleRawBoolPrints(fn, addFinding)
}

func checkExampleOpaqueLines(fnName string, lines []exampleOutputLine, addFinding func(token.Pos, string, string)) {
	nonEmpty := 0
	allBareScalars := true
	for _, ln := range lines {
		toks := strings.Fields(ln.text)
		if len(toks) == 0 {
			continue
		}
		nonEmpty++
		opaqueCount := 0
		scalarCount := 0
		for _, tok := range toks {
			if tok == "true" || tok == "false" || tok == "<nil>" {
				opaqueCount++
			}
			if isScalarToken(tok) {
				scalarCount++
			}
		}
		labeled := strings.ContainsAny(ln.text, ":=") || strings.Contains(ln.text, "->")
		structured := strings.ContainsAny(ln.text, "[{")
		lineAllScalar := scalarCount == len(toks) && !labeled && !structured
		if !lineAllScalar {
			allBareScalars = false
		}
		if opaqueCount == len(toks) || (opaqueCount >= 2 && !labeled) || (opaqueCount >= 1 && lineAllScalar) {
			addFinding(ln.pos, "example-opaque-output",
				fmt.Sprintf("%s has opaque output %q; print labeled values or resulting state verifiable by inspection", fnName, ln.text))
		}
	}
	if nonEmpty > 0 && allBareScalars {
		addFinding(lines[0].pos, "example-opaque-output",
			fmt.Sprintf("%s prints only bare scalar values; print labeled values or resulting state verifiable by inspection", fnName))
	}
}

func checkExampleRawBoolPrints(fn *ast.FuncDecl, addFinding func(token.Pos, string, string)) {
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok || pkg.Name != "fmt" {
			return true
		}
		switch sel.Sel.Name {
		case "Print", "Println", "Printf":
		default:
			return true
		}
		hasBoolExpr := false
		hasLabel := false
		for _, arg := range call.Args {
			if isBoolBinaryExpr(arg) {
				hasBoolExpr = true
			}
			if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if unq, err := strconv.Unquote(lit.Value); err == nil && hasASCIILetter(unq) {
					hasLabel = true
				}
			}
		}
		if hasBoolExpr && !hasLabel {
			addFinding(call.Pos(), "example-opaque-output",
				fmt.Sprintf("%s prints a raw boolean expression without a descriptive label", fn.Name.Name))
		}
		return true
	})
}

func isScalarToken(tok string) bool {
	if tok == "true" || tok == "false" || tok == "<nil>" {
		return true
	}
	_, err := strconv.ParseFloat(tok, 64)
	return err == nil
}

func isBoolBinaryExpr(expr ast.Expr) bool {
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok {
		return false
	}
	switch bin.Op {
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
		return true
	}
	return false
}

func hasASCIILetter(s string) bool {
	for i := range len(s) {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			return true
		}
	}
	return false
}

func bodyHasAssertion(block *ast.BlockStmt, helpers map[string]*ast.BlockStmt, visited map[string]bool) bool {
	found := false
	ast.Inspect(block, func(n ast.Node) bool {
		if found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch fun := call.Fun.(type) {
		case *ast.SelectorExpr:
			sel := fun.Sel.Name
			if sel == "Run" {
				if len(call.Args) >= 2 {
					switch cb := call.Args[1].(type) {
					case *ast.FuncLit:
						if cb.Body != nil && bodyHasAssertion(cb.Body, helpers, visited) {
							found = true
						}
					case *ast.Ident:
						if body, ok := helpers[cb.Name]; ok && !visited[cb.Name] {
							visited[cb.Name] = true
							if bodyHasAssertion(body, helpers, visited) {
								found = true
							}
						}
					}
				}
				return false
			}
			if isAssertionMethod(sel) {
				found = true
				return false
			}
			if pkg, ok := fun.X.(*ast.Ident); ok && pkg.Name == "proptest" && isProptestAssertion(sel) {
				found = true
				return false
			}
		case *ast.Ident:
			name := fun.Name
			lower := strings.ToLower(name)
			if name == "panic" ||
				strings.HasPrefix(lower, "assert") ||
				strings.HasPrefix(lower, "check") ||
				strings.HasPrefix(lower, "verify") ||
				strings.HasPrefix(lower, "must") ||
				name == "measureRetention" {
				found = true
				return false
			}
			if body, ok := helpers[name]; ok && !visited[name] {
				visited[name] = true
				if bodyHasAssertion(body, helpers, visited) {
					found = true
					return false
				}
			}
		}
		return true
	})
	return found
}

func isAssertionMethod(name string) bool {
	switch name {
	case "Error", "Errorf", "Fatal", "Fatalf", "Fail", "FailNow", "Check":
		return true
	}
	return false
}

func isProptestAssertion(name string) bool {
	switch name {
	case "Check", "Equal", "EqualFunc", "SliceEqual", "True", "False", "Panics",
		"Map", "SequencedMap", "SortedMap", "Set", "SequencedSet", "SortedSet",
		"Deque", "Queue", "Monoid", "CommutativeMonoid", "JoinSemilattice",
		"DistributiveLattice", "MonoidHomomorphism":
		return true
	}
	return strings.HasPrefix(name, "Assert")
}

func checkDiscardedRecover(block *ast.BlockStmt, addFinding func(token.Pos, string, string)) {
	ast.Inspect(block, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.ExprStmt:
			if isRecoverCall(stmt.X) {
				addFinding(stmt.Pos(), "discarded-recover", "bare recover() discards the panic value; assert the expected panic")
			}
		case *ast.AssignStmt:
			for i, rhs := range stmt.Rhs {
				if !isRecoverCall(rhs) {
					continue
				}
				if i < len(stmt.Lhs) {
					if id, ok := stmt.Lhs[i].(*ast.Ident); ok && id.Name == "_" {
						addFinding(stmt.Pos(), "discarded-recover", "_ = recover() swallows panics without verifying a panic occurred")
					}
				}
			}
		}
		return true
	})
}

func isRecoverCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	id, ok := call.Fun.(*ast.Ident)
	return ok && id.Name == "recover" && len(call.Args) == 0
}

func checkConstantRapidCheck(block *ast.BlockStmt, helpers map[string]*ast.BlockStmt, addFinding func(token.Pos, string, string)) {
	ast.Inspect(block, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok {
			return true
		}
		var cb *ast.FuncLit
		if pkg.Name == "proptest" && sel.Sel.Name == "Check" && len(call.Args) >= 3 {
			cb, _ = call.Args[2].(*ast.FuncLit)
		} else if pkg.Name == "rapid" && sel.Sel.Name == "Check" && len(call.Args) >= 2 {
			cb, _ = call.Args[1].(*ast.FuncLit)
		}
		if cb == nil || cb.Body == nil {
			return true
		}
		if !bodyUsesRapid(cb.Body, helpers, make(map[string]bool)) {
			addFinding(call.Pos(), "constant-rapid-check", "rapid/proptest.Check callback never calls Draw or Repeat")
		}
		return true
	})
}

func bodyUsesRapid(block *ast.BlockStmt, helpers map[string]*ast.BlockStmt, visited map[string]bool) bool {
	found := false
	ast.Inspect(block, func(n ast.Node) bool {
		if found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch fun := call.Fun.(type) {
		case *ast.SelectorExpr:
			if fun.Sel.Name == "Draw" || fun.Sel.Name == "Repeat" {
				found = true
				return false
			}
			// Generators passed to Draw inside helper functions are typically
			// invoked via rapid.T methods.
			if id, ok := fun.X.(*ast.Ident); ok && id.Name == "rapid" && fun.Sel.Name == "MakeCheck" {
				found = true
				return false
			}
		case *ast.Ident:
			if body, ok := helpers[fun.Name]; ok && !visited[fun.Name] {
				visited[fun.Name] = true
				if bodyUsesRapid(body, helpers, visited) {
					found = true
					return false
				}
			}
		}
		return true
	})
	return found
}

func checkUnusedBigOSize(block *ast.BlockStmt, addFinding func(token.Pos, string, string)) {
	ast.Inspect(block, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok || pkg.Name != "proptest" {
			return true
		}
		var cb *ast.FuncLit
		switch sel.Sel.Name {
		case "AssertBigO":
			if len(call.Args) >= 5 {
				cb, _ = call.Args[4].(*ast.FuncLit)
			}
		case "AssertBigOBatch":
			if len(call.Args) >= 6 {
				cb, _ = call.Args[5].(*ast.FuncLit)
			}
		}
		if cb == nil || cb.Body == nil || cb.Type.Params == nil || len(cb.Type.Params.List) == 0 {
			return true
		}
		firstParam := cb.Type.Params.List[0]
		if len(firstParam.Names) == 0 || firstParam.Names[0].Name == "_" {
			addFinding(cb.Pos(), "unused-bigo-size", fmt.Sprintf("proptest.%s prepare callback ignores scale parameter n", sel.Sel.Name))
			return true
		}
		paramName := firstParam.Names[0].Name
		used := false
		ast.Inspect(cb.Body, func(inner ast.Node) bool {
			if used {
				return false
			}
			if id, ok := inner.(*ast.Ident); ok && id.Name == paramName {
				used = true
				return false
			}
			return true
		})
		if !used {
			addFinding(cb.Pos(), "unused-bigo-size", fmt.Sprintf("proptest.%s prepare callback never references scale parameter %q", sel.Sel.Name, paramName))
		}
		return true
	})
}

func checkUnusedTableFields(fn *ast.FuncDecl, addFinding func(token.Pos, string, string)) {
	// Collect all selector names referenced anywhere inside fn.Body.
	selected := make(map[string]bool)
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			selected[sel.Sel.Name] = true
		}
		return true
	})

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		comp, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		arr, ok := comp.Type.(*ast.ArrayType)
		if !ok || arr.Len != nil {
			return true
		}
		st, ok := arr.Elt.(*ast.StructType)
		if !ok || st.Fields == nil {
			return true
		}
		for _, field := range st.Fields.List {
			for _, name := range field.Names {
				if name.Name == "_" {
					continue
				}
				if !selected[name.Name] {
					addFinding(name.Pos(), "unused-table-field", fmt.Sprintf("table struct field %q in %s is never read", name.Name, fn.Name.Name))
				}
			}
		}
		return true
	})
}

func checkFuzzEarlyReturnBeforeAssert(block *ast.BlockStmt, addFinding func(token.Pos, string, string)) {
	ast.Inspect(block, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Fuzz" || len(call.Args) < 1 {
			return true
		}
		cb, ok := call.Args[0].(*ast.FuncLit)
		if !ok || cb.Body == nil {
			return true
		}
		walkFuzzStatements(cb.Body.List, false, addFinding)
		return true
	})
}

func walkFuzzStatements(stmts []ast.Stmt, outerHasPostAssert bool, addFinding func(token.Pos, string, string)) {
	for idx, st := range stmts {
		hasPostAssert := outerHasPostAssert
		if !hasPostAssert {
			for _, after := range stmts[idx+1:] {
				if stmtHasAssert(after) {
					hasPostAssert = true
					break
				}
			}
		}
		switch s := st.(type) {
		case *ast.ForStmt:
			if hasPostAssert && s.Body != nil {
				flagLoopReturns(s.Body, addFinding)
			} else if s.Body != nil {
				walkFuzzStatements(s.Body.List, false, addFinding)
			}
		case *ast.RangeStmt:
			if hasPostAssert && s.Body != nil {
				flagLoopReturns(s.Body, addFinding)
			} else if s.Body != nil {
				walkFuzzStatements(s.Body.List, false, addFinding)
			}
		case *ast.BlockStmt:
			walkFuzzStatements(s.List, hasPostAssert, addFinding)
		case *ast.IfStmt:
			if s.Body != nil {
				walkFuzzStatements(s.Body.List, hasPostAssert, addFinding)
			}
			if s.Else != nil {
				walkFuzzStatements([]ast.Stmt{s.Else}, hasPostAssert, addFinding)
			}
		case *ast.SwitchStmt:
			if s.Body != nil {
				for _, cc := range s.Body.List {
					if c, ok := cc.(*ast.CaseClause); ok {
						walkFuzzStatements(c.Body, hasPostAssert, addFinding)
					}
				}
			}
		case *ast.TypeSwitchStmt:
			if s.Body != nil {
				for _, cc := range s.Body.List {
					if c, ok := cc.(*ast.CaseClause); ok {
						walkFuzzStatements(c.Body, hasPostAssert, addFinding)
					}
				}
			}
		}
	}
}

func flagLoopReturns(loopBody *ast.BlockStmt, addFinding func(token.Pos, string, string)) {
	ast.Inspect(loopBody, func(inner ast.Node) bool {
		if _, isLit := inner.(*ast.FuncLit); isLit {
			return false
		}
		if ret, isRet := inner.(*ast.ReturnStmt); isRet {
			addFinding(ret.Pos(), "fuzz-early-return-before-assert", "return inside f.Fuzz loop skips post-loop assertions; use break or continue")
		}
		return true
	})
}

func stmtHasAssert(stmt ast.Stmt) bool {
	found := false
	ast.Inspect(stmt, func(n ast.Node) bool {
		if found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch fun := call.Fun.(type) {
		case *ast.SelectorExpr:
			if isAssertionMethod(fun.Sel.Name) {
				found = true
				return false
			}
			if id, ok := fun.X.(*ast.Ident); ok && id.Name == "proptest" && isProptestAssertion(fun.Sel.Name) {
				found = true
				return false
			}
		case *ast.Ident:
			name := fun.Name
			lower := strings.ToLower(name)
			if name == "panic" ||
				strings.HasPrefix(lower, "assert") ||
				strings.HasPrefix(lower, "check") ||
				strings.HasPrefix(lower, "verify") ||
				strings.HasPrefix(lower, "must") {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

func checkUnguardedOkIfInProp(block *ast.BlockStmt, addFinding func(token.Pos, string, string)) {
	ast.Inspect(block, func(n ast.Node) bool {
		ifStmt, ok := n.(*ast.IfStmt)
		if !ok || ifStmt.Init == nil || ifStmt.Else != nil || ifStmt.Body == nil {
			return true
		}
		cond, ok := ifStmt.Cond.(*ast.Ident)
		if !ok || cond.Name != "ok" {
			return true
		}
		assign, ok := ifStmt.Init.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) < 2 || len(assign.Rhs) != 1 {
			return true
		}
		lastLHS, ok := assign.Lhs[len(assign.Lhs)-1].(*ast.Ident)
		if !ok || lastLHS.Name != "ok" {
			return true
		}
		if _, isCall := assign.Rhs[0].(*ast.CallExpr); !isCall {
			return true
		}
		if blockHasAssert(ifStmt.Body) {
			addFinding(ifStmt.Pos(), "unguarded-ok-if-in-prop", "if ..., ok := call(); ok { assert } without else can pass vacuously when ok is false")
		}
		return true
	})
}

func blockHasAssert(block *ast.BlockStmt) bool {
	for _, st := range block.List {
		if stmtHasAssert(st) {
			return true
		}
	}
	return false
}

func checkLoopOnlyOrderAssert(block *ast.BlockStmt, addFinding func(token.Pos, string, string)) {
	ast.Inspect(block, func(n ast.Node) bool {
		b, ok := n.(*ast.BlockStmt)
		if !ok {
			return true
		}
		collected := make(map[string]bool)
		lenChecked := make(map[string]bool)
		for _, st := range b.List {
			if assign, ok := st.(*ast.AssignStmt); ok && len(assign.Lhs) == 1 && len(assign.Rhs) == 1 {
				if lhs, ok := assign.Lhs[0].(*ast.Ident); ok && isCollectCall(assign.Rhs[0]) {
					collected[lhs.Name] = true
				}
			}
			// Mark variables whose length is checked before the loop.
			switch st.(type) {
			case *ast.ExprStmt, *ast.IfStmt:
				if stmtHasAssert(st) {
					ast.Inspect(st, func(inner ast.Node) bool {
						c, ok := inner.(*ast.CallExpr)
						if !ok {
							return true
						}
						if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "len" && len(c.Args) == 1 {
							if arg, ok := c.Args[0].(*ast.Ident); ok {
								lenChecked[arg.Name] = true
							}
						}
						if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
							if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "proptest" &&
								(sel.Sel.Name == "SliceEqual" || sel.Sel.Name == "Equal") {
								for _, a := range c.Args {
									if arg, ok := a.(*ast.Ident); ok {
										lenChecked[arg.Name] = true
									}
								}
							}
						}
						return true
					})
				}
			}
			if forStmt, ok := st.(*ast.ForStmt); ok {
				if target := isPairwiseOrderLoop(forStmt); target != "" && collected[target] && !lenChecked[target] {
					addFinding(forStmt.Pos(), "loop-only-order-assert", fmt.Sprintf("loop over %q starts at 1 without asserting len(%s) or Len() first", target, target))
				}
			}
		}
		return true
	})
}

func isCollectCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return (pkg.Name == "proptest" && sel.Sel.Name == "CollectSeq") ||
		(pkg.Name == "slices" && sel.Sel.Name == "Collect")
}

func isPairwiseOrderLoop(f *ast.ForStmt) string {
	init, ok := f.Init.(*ast.AssignStmt)
	if !ok || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		return ""
	}
	lit, ok := init.Rhs[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.INT || lit.Value != "1" {
		return ""
	}
	cond, ok := f.Cond.(*ast.BinaryExpr)
	if !ok || cond.Op != token.LSS {
		return ""
	}
	lenCall, ok := cond.Y.(*ast.CallExpr)
	if !ok || len(lenCall.Args) != 1 {
		return ""
	}
	lenFn, ok := lenCall.Fun.(*ast.Ident)
	if !ok || lenFn.Name != "len" {
		return ""
	}
	arg, ok := lenCall.Args[0].(*ast.Ident)
	if !ok {
		return ""
	}
	return arg.Name
}

func checkSliceLenAfterVariadic(block *ast.BlockStmt, addFinding func(token.Pos, string, string)) {
	ast.Inspect(block, func(n ast.Node) bool {
		b, ok := n.(*ast.BlockStmt)
		if !ok {
			return true
		}
		passedVariadic := make(map[string]bool)
		for _, st := range b.List {
			// Clear tracking if slice variable is reassigned.
			if assign, ok := st.(*ast.AssignStmt); ok {
				for _, lhs := range assign.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						delete(passedVariadic, id.Name)
					}
				}
			}
			// Check for len(s) assertion after passing s... to a call.
			if stmtHasAssert(st) {
				ast.Inspect(st, func(inner ast.Node) bool {
					c, ok := inner.(*ast.CallExpr)
					if !ok {
						return true
					}
					if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "len" && len(c.Args) == 1 {
						if arg, ok := c.Args[0].(*ast.Ident); ok && passedVariadic[arg.Name] {
							addFinding(c.Pos(), "slice-len-after-variadic", fmt.Sprintf("asserting len(%s) after passing %s... is tautological because Go passes slice headers by value", arg.Name, arg.Name))
						}
					}
					return true
				})
			}
			// Record any slice identifier passed with ... in this statement
			// (skipping built-in append, which returns the updated slice).
			ast.Inspect(st, func(inner ast.Node) bool {
				c, ok := inner.(*ast.CallExpr)
				if !ok || !c.Ellipsis.IsValid() || len(c.Args) == 0 {
					return true
				}
				if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "append" {
					return true
				}
				if id, ok := c.Args[len(c.Args)-1].(*ast.Ident); ok {
					passedVariadic[id.Name] = true
				}
				return true
			})
		}
		return true
	})
}

func checkUncheckedMapLookupInAssert(block *ast.BlockStmt, addFinding func(token.Pos, string, string)) {
	localMaps := make(map[string]bool)
	ast.Inspect(block, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for i, rhs := range assign.Rhs {
			if i >= len(assign.Lhs) {
				continue
			}
			lhs, ok := assign.Lhs[i].(*ast.Ident)
			if !ok {
				continue
			}
			if isMapExpr(rhs) {
				localMaps[lhs.Name] = true
			}
		}
		return true
	})
	if len(localMaps) == 0 {
		return
	}

	var walk func(n ast.Node, rangeVals map[string]bool)
	walk = func(n ast.Node, rangeVals map[string]bool) {
		if n == nil {
			return
		}
		switch node := n.(type) {
		case *ast.RangeStmt:
			next := make(map[string]bool, len(rangeVals)+1)
			for k, v := range rangeVals {
				next[k] = v
			}
			if valID, ok := node.Value.(*ast.Ident); ok {
				if xID, ok := node.X.(*ast.Ident); ok && localMaps[xID.Name] {
					next[valID.Name] = true
				}
			}
			walk(node.Body, next)
		case *ast.CallExpr:
			if sel, ok := node.Fun.(*ast.SelectorExpr); ok {
				if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "proptest" &&
					(sel.Sel.Name == "Equal" || sel.Sel.Name == "SliceEqual") && len(node.Args) == 4 {
					argA, argB := node.Args[2], node.Args[3]
					checkPair := func(lhs, rhs ast.Expr) {
						if idx, ok := lhs.(*ast.IndexExpr); ok {
							if mapID, ok := idx.X.(*ast.Ident); ok && localMaps[mapID.Name] {
								if valID, ok := rhs.(*ast.Ident); ok && rangeVals[valID.Name] {
									addFinding(idx.Pos(), "unchecked-map-lookup-in-assert", fmt.Sprintf("direct map lookup %s[...] compared to range value %q inside proptest.%s can match missing keys against zero values; use comma-ok", mapID.Name, valID.Name, sel.Sel.Name))
								}
							}
						}
					}
					checkPair(argA, argB)
					checkPair(argB, argA)
				}
			}
			for _, arg := range node.Args {
				walk(arg, rangeVals)
			}
		default:
			ast.Inspect(n, func(child ast.Node) bool {
				if child == n {
					return true
				}
				switch child.(type) {
				case *ast.RangeStmt, *ast.CallExpr:
					walk(child, rangeVals)
					return false
				}
				return true
			})
		}
	}
	walk(block, map[string]bool{})
}

func isMapExpr(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.CompositeLit:
		_, ok := e.Type.(*ast.MapType)
		return ok
	case *ast.CallExpr:
		if id, ok := e.Fun.(*ast.Ident); ok && id.Name == "make" && len(e.Args) >= 1 {
			_, ok := e.Args[0].(*ast.MapType)
			return ok
		}
	}
	return false
}

func checkRawPeakGuard(block *ast.BlockStmt, addFinding func(token.Pos, string, string)) {
	ast.Inspect(block, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.IfStmt:
			ast.Inspect(node.Cond, func(inner ast.Node) bool {
				bin, ok := inner.(*ast.BinaryExpr)
				if !ok {
					return true
				}
				if bin.Op == token.GTR && isIdentName(bin.X, "peak") && isIntLitZero(bin.Y) {
					addFinding(bin.Pos(), "raw-peak-guard", "use assertMemoryReclaimed or measureRetention instead of guarding with peak > 0")
				} else if bin.Op == token.LSS && isIntLitZero(bin.X) && isIdentName(bin.Y, "peak") {
					addFinding(bin.Pos(), "raw-peak-guard", "use assertMemoryReclaimed or measureRetention instead of guarding with 0 < peak")
				}
				return true
			})
		case *ast.BinaryExpr:
			if node.Op == token.QUO {
				if c, ok := node.Y.(*ast.CallExpr); ok {
					if fn, ok := c.Fun.(*ast.Ident); ok && fn.Name == "float64" && len(c.Args) == 1 {
						if id, ok := c.Args[0].(*ast.Ident); ok && id.Name == "peak" {
							addFinding(node.Pos(), "raw-peak-guard", "use assertMemoryReclaimed or measureRetention instead of dividing by float64(peak)")
						}
					}
				}
			}
		}
		return true
	})
}

func isIdentName(expr ast.Expr, name string) bool {
	id, ok := expr.(*ast.Ident)
	return ok && id.Name == name
}

func isIntLitZero(expr ast.Expr) bool {
	lit, ok := expr.(*ast.BasicLit)
	return ok && lit.Kind == token.INT && lit.Value == "0"
}
