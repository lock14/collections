## Summary

Summarize the problem or motivation in one or two short sentences, then list the changes as atomic bullets using a
`- **Group**:` stem with one indented sub-bullet per package or change.

## Type of change

- [ ] Bug fix (non-breaking change that fixes an issue)
- [ ] New feature (non-breaking change that adds capability)
- [ ] Breaking change (fix or feature that changes existing public behavior)
- [ ] Performance optimization (latency, CPU, memory, or allocation improvement)
- [ ] Documentation update
- [ ] Tooling, CI, or build configuration

## Architecture checklist

- [ ] **Generics and type safety**: Uses Go generics cleanly and avoids unnecessary `any` boxing or runtime assertions.
- [ ] **Interface compliance**: Concrete structs declare compile-time assertions for standard library interfaces
  (`fmt.Stringer`, `encoding.BinaryMarshaler`, `encoding.BinaryUnmarshaler`, `encoding.BinaryAppender`, `io.WriterTo`).
- [ ] **Standard iteration**: Exposes Go 1.24+ `iter.Seq` or `iter.Seq2` iterators that stop when `yield` returns
  `false`.
- [ ] **Zero-allocation reads**: Read paths such as `Get`, `Has`, `Peek`, and `Len` report `0 B/op` and `0 allocs/op`.
- [ ] **Stringer**: Implements `fmt.Stringer` matching Go slice `[e1 e2]`, map `map[k:v]`, or graph formatting.
- [ ] **Zero-value and panic semantics**: Non-comparator zero values work safely, empty extractions return comma-OK,
  out-of-bounds indexing and invalid options panic, and targeted deletions act as silent no-ops.
- [ ] **Package layout**: Follows the five-file layout (`<pkg>.go`, `<pkg>_test.go`, `prop_test.go`, `bench_test.go`,
  `example_test.go`).

## Verification

- [ ] Ran `gofmt -s -w .` and `go mod tidy && git diff --exit-code go.mod go.sum` with clean diffs.
- [ ] Ran `go test -race ./...` with all unit, property, and complexity tests passing.
- [ ] Ran `golangci-lint run ./...` (or `revive`, `staticcheck`, and `go vet`) and `govulncheck ./...` with zero issues.
- [ ] Added or updated table-driven unit tests in `<pkg>_test.go` and property or complexity suites in `prop_test.go`.
- [ ] Added or updated black-box benchmarks in `bench_test.go` and checked regressions with `benchdiff` and `benchstat`.
- [ ] Added or updated runnable examples with `// Output:` or `// Unordered output:` in `example_test.go`.
- [ ] Synchronized Go doc comments, `README.md`, `CONTRIBUTING.md`, `AGENTS.md`, `llms.txt`, and
  `skills/go-collections/SKILL.md`.
