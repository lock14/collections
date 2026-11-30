## Summary

Summarize the problem or motivation in one or two short sentences, then list the key changes below.

## Type of change

- [ ] Bug fix (non-breaking change that fixes an issue)
- [ ] New feature (non-breaking change that adds capability)
- [ ] Breaking change (fix or feature that changes existing public behavior)
- [ ] Performance optimization (latency, CPU, memory, or allocation improvement)
- [ ] Documentation update
- [ ] Tooling, CI, or build configuration

## Architecture checklist

- [ ] **Generics and type safety**: Uses Go generics cleanly and avoids unnecessary `any` boxing or runtime assertions.
- [ ] **Interface compliance**: Concrete structs declare compile-time assertions
  (`var _ collections.Interface = (*Type)(nil)`).
- [ ] **Standard iteration**: Exposes Go 1.23+ `iter.Seq` or `iter.Seq2` iterators that stop immediately when `yield`
  returns `false`.
- [ ] **Zero-allocation reads**: Read operations (`Get`, `Contains`, `Peek`, `Size`, and `Empty`) report `0 B/op` and
  `0 allocs/op` in benchmarks.
- [ ] **Stringer**: Implements `fmt.Stringer` matching Go slice `[e1 e2]`, map `map[k:v]`, or graph formatting.
- [ ] **Panic semantics**: Indexing panics out of bounds, empty positional extraction panics, and targeted map or set
  removals act as silent no-ops.
- [ ] **Package layout**: Follows the five-file package layout (`<pkg>.go`, `<pkg>_test.go`, `prop_test.go`,
  `bench_test.go`, and `example_test.go`).

## Verification

- [ ] Ran `gofmt -s -w .` with no unformatted files.
- [ ] Ran `go test -race ./...` with all unit tests passing.
- [ ] Ran `golangci-lint run ./...` (or `revive -config revive.toml ./...`, `staticcheck ./...`, and `go vet ./...`)
  with zero warnings.
- [ ] Added or updated table-driven unit tests in `<pkg>_test.go`.
- [ ] Added or updated black-box benchmarks in `bench_test.go` and checked regressions with `benchdiff` and `benchstat`.
- [ ] Added or updated runnable examples with `// Output:` or `// Unordered output:` in `example_test.go`.
- [ ] Synchronized Go doc comments, `README.md`, `CONTRIBUTING.md`, `AGENTS.md`, and `llms.txt`.
