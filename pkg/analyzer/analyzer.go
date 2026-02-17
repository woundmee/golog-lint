package analyzer

import (
	"go/ast"
	"go/token"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// main code from analyzer

var Analyzer = &analysis.Analyzer{
	Name:     "loglinter",
	Doc:      "custom linter from go log",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	// инспектор, который уже построил дерево
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	inspect.Preorder(nodeFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)

		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return
		}

		if !isLogMethod(selector.Sel.Name) {
			return
		}

		if !isLogger(selector.X) {
			return
		}

		checkLogMessages(pass, call)
	})

	return nil, nil
}

func isLogMethod(name string) bool {
	switch name {
	case "Info", "Infof", "Error", "Errorf", "Warn", "Warnf", "Debug", "Debugf":
		return true
	}
	return false
}

func isLogger(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return false
	}
	return ident.Name == "slog" || ident.Name == "zap" || ident.Name == "log"
}

func checkLogMessages(pass *analysis.Pass, call *ast.CallExpr) {
	if len(call.Args) == 0 {
		return
	}

	arg := call.Args[0]
	lit, ok := arg.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return
	}

	// убираю кавычки из значения
	msg := strings.Trim(lit.Value, `"`+"`")

	if len(msg) > 0 && unicode.IsUpper(rune(msg[0])) {
		pass.Reportf(arg.Pos(), "log message should start with a lowercase letter")
	}

	// проверка на инглиш язык
	for _, r := range msg {
		if r > unicode.MaxASCII {
			pass.Reportf(arg.Pos(), "log message should be in English only")
			break
		}
	}

	// разрешаю только буквы, цифры и пробелы
	for _, r := range msg {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ' ' {
			pass.Reportf(arg.Pos(), "log message should not contain special characters or emojis")
			break
		}
	}

	// чувствительные данные
	sensitiveKeywords := []string{"password", "token", "secret", "api_key", "apiKey"}
	lowerMsg := strings.ToLower(msg)

	for _, keyword := range sensitiveKeywords {
		if strings.Contains(lowerMsg, keyword) {
			pass.Reportf(arg.Pos(), "log message contains potentially sensitive data: %s", keyword)
			break
		}
	}
}
