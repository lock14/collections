// Package testlint provides zero-dependency Go AST checks that prevent
// tautological, vacuous, and unasserted tests from entering the repository.
//
// Checks run automatically as part of go test ./... via TestRepoTestHygiene.
// Targeted opt-outs require an explicit rule name and non-empty reason:
//
//	// testlint:ignore <rule>: <reason>
package testlint
