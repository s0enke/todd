//go:build ruleguard

// Package lint holds todd's own lint rules. golangci-lint reads them
// (.golangci.yml, gocritic's ruleguard); no build of todd has them.
package lint

import (
	"strings"

	"github.com/quasilyte/go-ruleguard/dsl"
)

// vcsAnswer flags an answer of the VCS port (GLOSSARY.md) whose failure is
// dropped with _ (#2165, Q156): the reader then takes a failure of git for an
// answer. The type of the port decides, no name of a method, so a new question
// is covered too. Test files and the port's test kit are exempt. The old places
// are the debt list in .golangci.yml.
func vcsAnswer(m dsl.Matcher) {
	m.Import("github.com/s0enke/todd/internal/vcs")

	// A question of the port: its last result is the error, or false.
	m.Match(`$_, _ := $v.$_($*_)`, `$_, _ = $v.$_($*_)`).
		Where(m["v"].Type.Implements("vcs.VCS") &&
			!m.File().Name.Matches(`_test\.go$`) && !m.File().PkgPath.Matches(`/vcs/vcstest$`)).
		Report("the failure of a VCS answer is dropped with _: pass it up (Q156)")

	// A function that gets the port as its first argument and fails with an error.
	m.Match(
		`_ = $f($v, $*_)`,
		`$_, _ := $f($v, $*_)`, `$_, _ = $f($v, $*_)`,
		`$_, $_, _ := $f($v, $*_)`, `$_, $_, _ = $f($v, $*_)`,
	).
		Where(m["v"].Type.Implements("vcs.VCS") && m["f"].Filter(failsWithError) &&
			!m.File().Name.Matches(`_test\.go$`)).
		Report("the error of $f, which asks the VCS port, is dropped with _: pass it up (Q156)")
}

// failsWithError says that the last result of a function is an error. The DSL
// has no type for a signature, only the text that the type checker prints.
func failsWithError(ctx *dsl.VarFilterContext) bool {
	return strings.HasSuffix(ctx.Type.String(), " error)") || strings.HasSuffix(ctx.Type.String(), ") error")
}
