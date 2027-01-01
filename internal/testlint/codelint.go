package testlint

import (
	"fmt"
	"go/ast"
	"go/doc/comment"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type parsedFile struct {
	rel  string
	file *ast.File
}

type pkgCodeInfo struct {
	name            string
	files           []parsedFile
	exportedTop     map[string]bool
	exportedTypes   map[string]bool
	typeMembers     map[string]map[string]bool
	stringerTypes   map[string]token.Pos
	stringerAsserts map[string]bool
}

// CheckCodeDir audits all non-test Go files in public packages under root and
// returns findings for concurrency primitives, interface{}/any boxing, missing
// fmt.Stringer assertions, and broken intra-package doc links.
func CheckCodeDir(root string) ([]Finding, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(absRoot)
	if err != nil {
		return nil, err
	}

	fset := token.NewFileSet()
	findings, err := checkCodePackage(fset, absRoot, absRoot)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if name == "internal" {
			subEntries, err := os.ReadDir(filepath.Join(absRoot, "internal"))
			if err != nil {
				return nil, err
			}
			for _, se := range subEntries {
				if !se.IsDir() {
					continue
				}
				sub := se.Name()
				if sub == "proptest" || sub == "workload" || sub == "testlint" || strings.HasPrefix(sub, ".") {
					continue
				}
				subDir := filepath.Join(absRoot, "internal", sub)
				pkgFindings, err := checkCodePackage(fset, absRoot, subDir)
				if err != nil {
					return nil, err
				}
				findings = append(findings, pkgFindings...)
			}
			continue
		}
		if name == "api" || name == "skills" || strings.HasPrefix(name, ".") {
			continue
		}
		dir := filepath.Join(absRoot, name)
		pkgFindings, err := checkCodePackage(fset, absRoot, dir)
		if err != nil {
			return nil, err
		}
		findings = append(findings, pkgFindings...)
	}
	return findings, nil
}

func checkCodePackage(fset *token.FileSet, root, dir string) ([]Finding, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	info := &pkgCodeInfo{
		exportedTop:     make(map[string]bool),
		exportedTypes:   make(map[string]bool),
		typeMembers:     make(map[string]map[string]bool),
		stringerTypes:   make(map[string]token.Pos),
		stringerAsserts: make(map[string]bool),
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		full := filepath.Join(dir, name)
		f, err := parser.ParseFile(fset, full, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		rel, err := filepath.Rel(root, full)
		if err != nil {
			rel = full
		}
		info.name = f.Name.Name
		info.files = append(info.files, parsedFile{rel: filepath.ToSlash(rel), file: f})
		indexPackageSymbols(info, f)
	}
	if len(info.files) == 0 {
		return nil, nil
	}

	var findings []Finding
	for _, pf := range info.files {
		findings = append(findings, checkCodeFile(fset, info, pf)...)
	}
	for typeName, pos := range info.stringerTypes {
		if !info.stringerAsserts[typeName] {
			fp := fset.Position(pos)
			rel := filepath.ToSlash(fp.Filename)
			if r, err := filepath.Rel(root, fp.Filename); err == nil {
				rel = filepath.ToSlash(r)
			}
			findings = append(findings, Finding{
				File:    rel,
				Line:    fp.Line,
				Rule:    "missing-stringer-assert",
				Message: fmt.Sprintf("type %s implements String() string without a var _ fmt.Stringer assertion", typeName),
			})
		}
	}
	return findings, nil
}

func indexPackageSymbols(info *pkgCodeInfo, f *ast.File) {
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if !s.Name.IsExported() {
						continue
					}
					info.exportedTop[s.Name.Name] = true
					info.exportedTypes[s.Name.Name] = true
					if info.typeMembers[s.Name.Name] == nil {
						info.typeMembers[s.Name.Name] = make(map[string]bool)
					}
					if st, ok := s.Type.(*ast.StructType); ok && st.Fields != nil {
						for _, fld := range st.Fields.List {
							for _, fn := range fld.Names {
								if fn.IsExported() {
									info.typeMembers[s.Name.Name][fn.Name] = true
								}
							}
						}
					}
				case *ast.ValueSpec:
					for i, n := range s.Names {
						if n.IsExported() {
							info.exportedTop[n.Name] = true
						}
						if n.Name == "_" && isStringerTypeExpr(s.Type) && i < len(s.Values) {
							if tname := assertedTypeName(s.Values[i]); tname != "" {
								info.stringerAsserts[tname] = true
							}
						}
					}
				}
			}
		case *ast.FuncDecl:
			if d.Recv == nil {
				if d.Name.IsExported() {
					info.exportedTop[d.Name.Name] = true
				}
				continue
			}
			if len(d.Recv.List) == 0 {
				continue
			}
			recv := receiverTypeName(d.Recv.List[0].Type)
			if recv == "" {
				continue
			}
			if info.typeMembers[recv] == nil {
				info.typeMembers[recv] = make(map[string]bool)
			}
			if d.Name.IsExported() {
				info.typeMembers[recv][d.Name.Name] = true
			}
			if d.Name.Name == "String" && isStringMethodSig(d.Type) {
				info.stringerTypes[recv] = d.Pos()
			}
		}
	}
}

func isStringerTypeExpr(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	return ok && ident.Name == "fmt" && sel.Sel.Name == "Stringer"
}

func assertedTypeName(expr ast.Expr) string {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return ""
	}
	fun := call.Fun
	for {
		pe, ok := fun.(*ast.ParenExpr)
		if !ok {
			break
		}
		fun = pe.X
	}
	return receiverTypeName(fun)
}

func isStringMethodSig(ft *ast.FuncType) bool {
	if ft.Params != nil && len(ft.Params.List) != 0 {
		return false
	}
	if ft.Results == nil || len(ft.Results.List) != 1 {
		return false
	}
	id, ok := ft.Results.List[0].Type.(*ast.Ident)
	return ok && id.Name == "string"
}

func checkCodeFile(fset *token.FileSet, info *pkgCodeInfo, pf parsedFile) []Finding {
	var findings []Finding
	add := func(pos token.Pos, rule, msg string) {
		findings = append(findings, Finding{
			File:    pf.rel,
			Line:    fset.Position(pos).Line,
			Rule:    rule,
			Message: msg,
		})
	}

	// 1. no-concurrency: forbid sync, sync/atomic, and go statements.
	for _, imp := range pf.file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		if path == "sync" || path == "sync/atomic" {
			add(imp.Pos(), "no-concurrency", fmt.Sprintf("public packages must not import %q", path))
		}
	}
	ast.Inspect(pf.file, func(n ast.Node) bool {
		if gs, ok := n.(*ast.GoStmt); ok {
			add(gs.Pos(), "no-concurrency", "public packages must not spawn goroutines")
		}
		return true
	})

	// 2. no-any-boxing: forbid interface{} / any outside type parameters.
	checkAnyBoxing(pf.file, add)

	// 3. broken-doc-link: verify intra-package [Symbol] and [Type.Method] links.
	checkDocLinks(pf.file, info, add)

	return findings
}

func checkAnyBoxing(file *ast.File, add func(token.Pos, string, string)) {
	var walk func(node ast.Node)
	walk = func(node ast.Node) {
		ast.Inspect(node, func(n ast.Node) bool {
			if n == nil {
				return false
			}
			switch d := n.(type) {
			case *ast.TypeSpec:
				checkNoAnyType(d.Type, add)
				return false
			case *ast.ValueSpec:
				checkNoAnyType(d.Type, add)
				for _, v := range d.Values {
					walk(v)
				}
				return false
			case *ast.FuncDecl:
				if d.Recv != nil {
					for _, r := range d.Recv.List {
						checkNoAnyType(r.Type, add)
					}
				}
				checkNoAnyType(d.Type, add)
				if d.Body != nil {
					walk(d.Body)
				}
				return false
			case *ast.FuncLit:
				checkNoAnyType(d.Type, add)
				if d.Body != nil {
					walk(d.Body)
				}
				return false
			case *ast.CompositeLit:
				checkNoAnyType(d.Type, add)
			case *ast.CaseClause:
				for _, expr := range d.List {
					checkNoAnyType(expr, add)
				}
				for _, st := range d.Body {
					walk(st)
				}
				return false
			case *ast.CallExpr:
				if id, ok := d.Fun.(*ast.Ident); ok && id.Name == "any" && len(d.Args) == 1 {
					add(id.Pos(), "no-any-boxing", "avoid any(...) boxing conversion")
					for _, arg := range d.Args {
						walk(arg)
					}
					return false
				}
				checkNoAnyType(d.Fun, add)
				if id, ok := d.Fun.(*ast.Ident); ok {
					if (id.Name == "make" || id.Name == "new") && len(d.Args) >= 1 {
						checkNoAnyType(d.Args[0], add)
					}
				}
			case *ast.IndexExpr:
				checkNoAnyType(d.Index, add)
			case *ast.IndexListExpr:
				for _, ix := range d.Indices {
					checkNoAnyType(ix, add)
				}
			case *ast.TypeAssertExpr:
				checkNoAnyType(d.Type, add)
			}
			return true
		})
	}
	walk(file)
}

func checkNoAnyType(expr ast.Expr, add func(token.Pos, string, string)) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *ast.Ident:
		if e.Name == "any" {
			add(e.Pos(), "no-any-boxing", "avoid any outside type parameter constraints")
		}
	case *ast.ParenExpr:
		checkNoAnyType(e.X, add)
	case *ast.InterfaceType:
		if e.Methods == nil || len(e.Methods.List) == 0 {
			add(e.Pos(), "no-any-boxing", "avoid interface{} outside type parameter constraints")
			return
		}
		for _, fld := range e.Methods.List {
			if len(fld.Names) == 0 {
				checkNoAnyType(fld.Type, add)
			}
		}
	case *ast.StarExpr:
		checkNoAnyType(e.X, add)
	case *ast.ArrayType:
		checkNoAnyType(e.Elt, add)
	case *ast.Ellipsis:
		checkNoAnyType(e.Elt, add)
	case *ast.MapType:
		checkNoAnyType(e.Key, add)
		checkNoAnyType(e.Value, add)
	case *ast.ChanType:
		checkNoAnyType(e.Value, add)
	case *ast.FuncType:
		checkFieldListNoAny(e.Params, add)
		checkFieldListNoAny(e.Results, add)
	case *ast.IndexExpr:
		checkNoAnyType(e.X, add)
		checkNoAnyType(e.Index, add)
	case *ast.IndexListExpr:
		checkNoAnyType(e.X, add)
		for _, idx := range e.Indices {
			checkNoAnyType(idx, add)
		}
	case *ast.StructType:
		checkFieldListNoAny(e.Fields, add)
	}
}

func checkFieldListNoAny(fl *ast.FieldList, add func(token.Pos, string, string)) {
	if fl == nil {
		return
	}
	for _, f := range fl.List {
		checkNoAnyType(f.Type, add)
	}
}

func checkDocLinks(file *ast.File, info *pkgCodeInfo, add func(token.Pos, string, string)) {
	var p comment.Parser
	p.LookupSym = func(_, _ string) bool { return true }
	checkGroup := func(cg *ast.CommentGroup) {
		if cg == nil {
			return
		}
		// Inspect raw bracketed [Ident] and [Type.Member] links directly as
		// well as parsed DocLinks so broken links are caught reliably.
		doc := p.Parse(cg.Text())
		var walkBlock func(b comment.Block)
		walkText := func(ts []comment.Text) {
			for _, t := range ts {
				switch v := t.(type) {
				case *comment.DocLink:
					if v.ImportPath != "" || v.Name == "" {
						continue
					}
					if v.Recv == "" {
						if !info.exportedTop[v.Name] {
							add(cg.Pos(), "broken-doc-link", fmt.Sprintf("doc link [%s] does not match an exported symbol in package %s", v.Name, info.name))
						}
						continue
					}
					if !info.exportedTypes[v.Recv] || !info.typeMembers[v.Recv][v.Name] {
						add(cg.Pos(), "broken-doc-link", fmt.Sprintf("doc link [%s.%s] does not match an exported method or field in package %s", v.Recv, v.Name, info.name))
					}
				case comment.Plain:
					checkPlainDocLinks(string(v), cg.Pos(), info, add)
				}
			}
		}
		walkBlock = func(b comment.Block) {
			switch blk := b.(type) {
			case *comment.Paragraph:
				walkText(blk.Text)
			case *comment.Heading:
				walkText(blk.Text)
			case *comment.List:
				for _, item := range blk.Items {
					for _, sub := range item.Content {
						walkBlock(sub)
					}
				}
			}
		}
		for _, blk := range doc.Content {
			walkBlock(blk)
		}
	}

	checkGroup(file.Doc)
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			checkGroup(d.Doc)
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					checkGroup(s.Doc)
				case *ast.ValueSpec:
					checkGroup(s.Doc)
				}
			}
		case *ast.FuncDecl:
			checkGroup(d.Doc)
		}
	}
}

func checkPlainDocLinks(text string, pos token.Pos, info *pkgCodeInfo, add func(token.Pos, string, string)) {
	for i := 0; i < len(text); i++ {
		if text[i] != '[' {
			continue
		}
		end := strings.IndexByte(text[i+1:], ']')
		if end <= 0 {
			continue
		}
		inner := text[i+1 : i+1+end]
		i += 1 + end
		// Only inspect Go doc-link shaped tokens: Type.Member where Type is
		// an exported type declared in this package.
		recv, member, ok := strings.Cut(inner, ".")
		if !ok || !info.exportedTypes[recv] || !isGoIdent(member) {
			continue
		}
		if !info.typeMembers[recv][member] {
			add(pos, "broken-doc-link", fmt.Sprintf("doc link [%s.%s] does not match an exported method or field in package %s", recv, member, info.name))
		}
	}
}

func isGoIdent(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		c := s[i]
		isLetter := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_'
		isDigit := c >= '0' && c <= '9'
		if i == 0 && !isLetter {
			return false
		}
		if !isLetter && !isDigit {
			return false
		}
	}
	return true
}
