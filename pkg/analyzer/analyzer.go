package analyzer

import (
	"fmt"
	"go/ast"
	"regexp"
	"strings"

	"github.com/artemfedorov/loglinter/pkg/rules"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

type sensitivePatternFlag struct {
	patterns []*regexp.Regexp
}

func (f *sensitivePatternFlag) String() string {
	strs := make([]string, len(f.patterns))
	for i, p := range f.patterns {
		strs[i] = p.String()
	}
	return strings.Join(strs, ",")
}

func (f *sensitivePatternFlag) Set(val string) error {
	re, err := regexp.Compile(val)
	if err != nil {
		return fmt.Errorf("invalid regex %q: %w", val, err)
	}
	f.patterns = append(f.patterns, re)
	return nil
}

var extraSensitivePatterns sensitivePatternFlag

var Analyzer = &analysis.Analyzer{
	Name:     "loglinter",
	Doc:      "Checks log messages for style violations: lowercase start, English only, no special chars, no sensitive data",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func init() {
	Analyzer.Flags.Var(
		&extraSensitivePatterns,
		"sensitive-pattern",
		"additional regex pattern to detect sensitive data in log messages (repeatable)",
	)
}

func run(pass *analysis.Pass) (interface{}, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	fileAliases := map[*ast.File]map[string]string{}

	insp.Preorder([]ast.Node{(*ast.File)(nil)}, func(n ast.Node) {
		file := n.(*ast.File)
		aliases := map[string]string{}
		for _, imp := range file.Imports {
			path := imp.Path.Value
			if len(path) >= 2 {
				path = path[1 : len(path)-1]
			}
			if imp.Name != nil && imp.Name.Name != "_" && imp.Name.Name != "." {
				aliases[imp.Name.Name] = path
			} else {
				parts := splitPath(path)
				aliases[parts] = path
			}
		}
		fileAliases[file] = aliases
	})

	insp.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		callExpr := n.(*ast.CallExpr)

		pos := callExpr.Pos()
		var aliases map[string]string
		for file, a := range fileAliases {
			if file.Pos() <= pos && pos <= file.End() {
				aliases = a
				break
			}
		}
		if aliases == nil {
			aliases = map[string]string{}
		}

		msg, ok := rules.IsLogCall(callExpr, aliases)
		if !ok {
			return
		}

		logCall := rules.LogCall{
			Pos:     callExpr.Pos(),
			Message: msg,
		}

		simpleCheckers := []func(rules.LogCall) *rules.Violation{
			rules.CheckLowercase,
			rules.CheckEnglishOnly,
			rules.CheckNoSpecialChars,
		}
		for _, check := range simpleCheckers {
			if v := check(logCall); v != nil {
				pass.Reportf(v.Pos, "[%s] %s", v.Rule, v.Message)
			}
		}

		if v := rules.CheckNoSensitiveData(logCall, extraSensitivePatterns.patterns...); v != nil {
			pass.Reportf(v.Pos, "[%s] %s", v.Rule, v.Message)
		}
	})

	return nil, nil
}

func splitPath(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return path[i+1:]
		}
	}
	return path
}
