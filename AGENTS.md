# Agent instructions

This file defines always-on architecture invariants and verification gates for `github.com/lock14/collections`. Detailed
layout, contract, naming, and testing specifications live in [CONTRIBUTING.md](CONTRIBUTING.md) and load on demand.

## Always-on invariants

- **Generics and type safety**: Use Go 1.24+ generics with zero external runtime dependencies. Avoid `interface{}` or
  `any` boxing and runtime type assertions where type parameters apply.
- **Standard library interfaces**: Expose concrete generic types directly.
  Implement `fmt.Stringer`, `encoding.BinaryMarshaler`/`BinaryUnmarshaler`/`BinaryAppender`, and `io.WriterTo` where
  applicable, with compile-time assertions (`var _ fmt.Stringer = (*Type)(nil)`).
- **Standard iteration and predicates**:
  - Use `iter.Seq[T]` and `iter.Seq2[K, V]`, stopping immediately when `yield` returns `false`.
  - Accept unnamed `func(a, b T) int` comparators matching `cmp.Compare`.
  - On set types, implement sequence-based `DeleteAll` and `HasAll`, plus predicate-based `DeleteFunc` and `RetainFunc`.
  - On set types, implement same-type `Union`, `Intersect`, `Difference`, and `Equal`.
- **Non-concurrent by design**: Never add internal mutexes, sync primitives, or goroutines to collection structs.
- **Zero-allocation reads**: Keep `Get`, `Has`, `Peek`, and `Len` at `0 B/op` and `0 allocs/op` in benchmarks.
- **Predictable memory and growth**: Use amortized O(1) growth, scope `Clear` and word scans to active elements, and
  keep `# Complexity` doc bounds synchronized with code.
- **General-purpose trade-offs**: Optimize for broad real-world workloads verified in `internal/workload`, not narrow
  microbenchmarks. Reject default-only fast paths or unbounded peak-memory retention without clear workload gains.
- **Code hygiene**: Never shadow Go built-ins (`max`, `min`, `len`, `cap`, `new`, or `delete`). Wrap Go doc comments
  at 80 columns and run `gofmt -s -w .` after edits.
- **Timeless docs and illustrative examples**: Frame docs around current observable behavior without past-decision
  history or internal refactor mechanics. Keep `example_test.go` focused on domain-grounded scenarios and key methods
  with labeled, human-verifiable outputs covering exported constructors, functions, and methods.
- **Continuous learning**: Codify user corrections to architecture, style, or workflow rules in `AGENTS.md` or
  [CONTRIBUTING.md](CONTRIBUTING.md).

## Progressive disclosure

Read the matching section of [CONTRIBUTING.md](CONTRIBUTING.md) before starting task-specific work:

| Task | Reference section |
| :--- | :--- |
| Adding or modifying a package | [Package architecture and file structure](CONTRIBUTING.md#package-architecture-and-file-structure) |
| Choosing receiver names or doc formatting | [Naming and code style](CONTRIBUTING.md#naming-and-code-style) |
| Checking Stringer, zero-value, or panic semantics | [Contract matrix](CONTRIBUTING.md#contract-matrix) |
| Writing unit, property, or complexity tests | [Development setup and workflow](CONTRIBUTING.md#development-setup-and-workflow) |
| Running fuzzing, mutation tests, or audits | [Mutation testing and clean-room audits](CONTRIBUTING.md#mutation-testing-and-clean-room-audits) |
| Adding benchmarks, workloads, or examples | [Benchmarking and performance regression verification](CONTRIBUTING.md#benchmarking-and-performance-regression-verification) |
| Committing, opening PRs, or cutting releases | [Pull request and release guidelines](CONTRIBUTING.md#pull-request-and-release-guidelines) |

## Documentation synchronization

When public APIs, constructors, or package layouts change, update these files in the same pull request:

- Package Go doc comments and [collections.go](collections.go)
- [README.md](README.md) (strictly end-user facing; no contributor or agent rules)
- [CONTRIBUTING.md](CONTRIBUTING.md) and this file
- [llms.txt](llms.txt) and [skills/go-collections/SKILL.md](skills/go-collections/SKILL.md)
- [CHANGELOG.md](CHANGELOG.md) when preparing a release

## Pre-completion verification

Run all checks and confirm zero errors or warnings before completing any code change:

```bash
gofmt -s -w .
go mod verify
go mod tidy && git diff --exit-code go.mod go.sum
go test -race ./...
go test -v -run 'TestZeroAlloc|TestGC' ./internal/workload
CGO_ENABLED=0 GOARCH=386 go test ./...
GOOS=wasip1 GOARCH=wasm go build ./...
go tool -modfile=tools.mod golangci-lint run ./...
go tool -modfile=tools.mod govulncheck ./...
```

Library code supports Go 1.24+; local pinned tooling in `tools.mod` requires Go 1.27+. When intentionally changing
public APIs, update `api/api.txt` with `UPDATE_API_GOLDEN=1 go test ./internal/testlint -run TestPublicAPIGolden`.
