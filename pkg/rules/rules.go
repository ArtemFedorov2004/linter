package rules

import (
	"go/ast"
	"go/token"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/forPelevin/gomoji"
)

type LogCall struct {
	Pos     token.Pos
	Message string
	Raw     ast.Expr
}

var supportedLoggers = map[string][]string{
	"log/slog":        {"Debug", "Info", "Warn", "Error"},
	"go.uber.org/zap": {"Debug", "Info", "Warn", "Error", "DPanic", "Panic", "Fatal", "Sugar"},
	"slog":            {"Debug", "Info", "Warn", "Error"},
}

var sensitiveKeywords = []string{
	"password", "passwd", "pass",
	"token", "secret", "api_key", "apikey",
	"credential", "private_key", "privatekey",
	"access_key", "accesskey", "session",
}

var specialCharPattern = regexp.MustCompile(`[\.!@\?#$%^&*+=\[\]{}<>\\|~` + "`" + `]`)

type Violation struct {
	Pos     token.Pos
	Message string
	Rule    string
}

func CheckLowercase(call LogCall) *Violation {
	msg := call.Message
	if msg == "" {
		return nil
	}
	r, _ := utf8.DecodeRuneInString(msg)
	if unicode.IsUpper(r) {
		return &Violation{
			Pos:     call.Pos,
			Message: "log message should start with a lowercase letter: \"" + msg + "\"",
			Rule:    "lowercase",
		}
	}
	return nil
}

func CheckEnglishOnly(call LogCall) *Violation {
	msg := call.Message
	for _, r := range msg {
		if unicode.IsLetter(r) && !isEnglish(r) {
			return &Violation{
				Pos:     call.Pos,
				Message: "log message should be in English only: \"" + msg + "\"",
				Rule:    "english-only",
			}
		}
	}
	return nil
}

func isEnglish(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func CheckNoSpecialChars(call LogCall) *Violation {
	msg := call.Message
	if gomoji.ContainsEmoji(msg) {
		return &Violation{
			Pos:     call.Pos,
			Message: "log message should not contain emoji: \"" + msg + "\"",
			Rule:    "no-special-chars",
		}
	}
	if specialCharPattern.MatchString(msg) {
		return &Violation{
			Pos:     call.Pos,
			Message: "log message should not contain special characters: \"" + msg + "\"",
			Rule:    "no-special-chars",
		}
	}
	return nil
}

func CheckNoSensitiveData(call LogCall, extraPatterns ...*regexp.Regexp) *Violation {
	msgLower := strings.ToLower(call.Message)
	for _, keyword := range sensitiveKeywords {
		if strings.Contains(msgLower, keyword) {
			return &Violation{
				Pos:     call.Pos,
				Message: "log message may contain sensitive data (found keyword \"" + keyword + "\"): \"" + call.Message + "\"",
				Rule:    "no-sensitive-data",
			}
		}
	}
	for _, p := range extraPatterns {
		if match := p.FindString(call.Message); match != "" {
			return &Violation{
				Pos:     call.Pos,
				Message: "log message may contain sensitive data (matched pattern \"" + p.String() + "\"): \"" + call.Message + "\"",
				Rule:    "no-sensitive-data",
			}
		}
	}
	return nil
}

func IsLogCall(call *ast.CallExpr, importAliases map[string]string) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}

	pkgName, ok := resolvePackageName(sel)
	if !ok {
		return "", false
	}

	importPath, aliasFound := importAliases[pkgName]
	if !aliasFound {
		importPath = pkgName
	}

	methods, supported := supportedLoggers[importPath]
	if !supported {
		for pkg, fns := range supportedLoggers {
			parts := strings.Split(pkg, "/")
			if parts[len(parts)-1] == pkgName {
				methods = fns
				supported = true
				break
			}
		}
	}
	if !supported {
		return "", false
	}

	methodName := sel.Sel.Name

	isMethodSupported := false
	for _, m := range methods {
		if m == methodName {
			isMethodSupported = true
			break
		}
	}
	if !isMethodSupported {
		return "", false
	}

	if len(call.Args) == 0 {
		return "", false
	}
	val, ok := getStringArg(call.Args[0])
	if !ok {
		return "", false
	}
	return val, true
}

func getStringArg(expr ast.Expr) (string, bool) {
	switch v := expr.(type) {

	case *ast.BasicLit:
		if v.Kind != token.STRING {
			return "", false
		}
		val := v.Value
		if len(val) >= 2 {
			val = val[1 : len(val)-1]
		}
		return val, true

	case *ast.BinaryExpr:
		if v.Op != token.ADD {
			return "", false
		}
		left, ok1 := getStringArg(v.X)
		right, ok2 := getStringArg(v.Y)
		switch {
		case ok1 && ok2:
			return left + right, true
		case ok1:
			return left, true
		case ok2:
			return right, true
		}
	}

	return "", false
}

func resolvePackageName(sel *ast.SelectorExpr) (string, bool) {
	switch x := sel.X.(type) {
	case *ast.Ident:
		return x.Name, true
	case *ast.CallExpr:
		return resolveChainedPackageName(x)
	}
	return "", false
}

func resolveChainedPackageName(call *ast.CallExpr) (string, bool) {
	inner, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	ident, ok := inner.X.(*ast.Ident)
	if !ok {
		return "", false
	}
	return ident.Name, true
}
