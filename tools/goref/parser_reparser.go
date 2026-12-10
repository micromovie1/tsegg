// What test/parser_reparser.egg must print, from the Go code it ports:
// the full reparsed JS AST (plus ReparsedClones count and diagnostics) produced
// by reparser.go for JS files with JSDoc tags.
package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/locale"
	"github.com/microsoft/TypeScript/tsc/internal/parser"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

func hasText(k ast.Kind) bool {
	switch k {
	case ast.KindIdentifier, ast.KindPrivateIdentifier, ast.KindStringLiteral, ast.KindNumericLiteral, ast.KindBigIntLiteral,
		ast.KindRegularExpressionLiteral, ast.KindNoSubstitutionTemplateLiteral:
		return true
	}
	return false
}

func dump(n *ast.Node, depth int) {
	text := ""
	if hasText(n.Kind) {
		text = " |" + n.Text() + "|"
	}
	fmt.Printf("%s%s [%d,%d] %d%s\n", strings.Repeat("  ", depth), n.Kind.String(), n.Pos(), n.End(), n.Flags, text)
	n.ForEachChild(func(c *ast.Node) bool {
		dump(c, depth+1)
		return false
	})
}

type reparseCase struct {
	name string
	text string
}

func main() {
	cases := []reparseCase{
		{
			name: "typedef and namespace",
			text: "/**\n * @template {object} T\n * @typedef {Object} A.B.MyType\n * @property {T} a\n * @property {string} [b]\n */\n/**\n * @typedef {Object[]} Items\n * @property {number} id\n */\nconst x = 1;\n",
		},
		{
			name: "callback and import",
			text: "/**\n * @import { Foo } from \"./foo\"\n * @callback MyCb\n * @this {Window}\n * @param {string} a\n * @param {...number} rest\n * @returns {boolean}\n */\nconst y = 1;\n",
		},
		{
			name: "overload",
			text: "/**\n * @overload\n * @param {number} a\n * @returns {number}\n */\nfunction fn(a) { return a; }\nclass C {\n  /** @overload @param {string} s */\n  m(s) {}\n}\nconst o = {\n  /** @overload @param {string} s */\n  m(s) {}\n};\n",
		},
		{
			name: "type and satisfies",
			text: "/** @type {number} */\nvar a = 1;\n/** @type {string} */\nexports.s = \"hi\";\nfunction f(x) {\n  const y = /** @type {number} */ (x);\n  return /** @satisfies {number} */ (y);\n}\n/** @satisfies {{ k: number }} */\nconst obj = { k: 1 };\n/** @type {(n: number) => string} */\nfunction g(n) { return \"\"; }\n",
		},
		{
			name: "params returns this template",
			text: "/**\n * @template T\n * @this {Ctx}\n * @param {T} a\n * @param {number} [b]\n * @returns {T}\n */\nfunction id(a, b) { return a; }\n/** @template U */\nclass Box {}\n",
		},
		{
			name: "class heritage and modifiers",
			text: "/**\n * @extends {Base<string>}\n * @implements {I1}\n * @implements {I2}\n */\nclass Sub extends Base {\n  /** @private @readonly */\n  x = 1;\n  /** @protected @override */\n  m() {}\n}\nconst lit = {\n  /** @override */\n  m() {}\n};\n",
		},
	}

	for _, tc := range cases {
		fmt.Printf("=== %s\n", tc.name)
		opts := ast.SourceFileParseOptions{FileName: tspath.RootedFilePath("/" + strings.ReplaceAll(tc.name, " ", "_") + ".js")}
		file := parser.ParseSourceFile(opts, tc.text, core.ScriptKindJS)
		dump(file.AsNode(), 0)
		fmt.Printf("reparsed_clones=%d\n", len(file.ReparsedClones))
		for _, d := range file.Diagnostics() {
			fmt.Printf("error %d [%d,%d) %s\n", d.Code(), d.Pos(), d.End(), d.Localize(locale.Default))
		}
		for _, d := range file.JSDocDiagnostics() {
			fmt.Printf("jsdoc_error %d [%d,%d) %s\n", d.Code(), d.Pos(), d.End(), d.Localize(locale.Default))
		}
	}
}
