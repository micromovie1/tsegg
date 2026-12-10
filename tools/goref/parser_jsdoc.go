// What test/parser_jsdoc.egg must print, from the Go code it ports:
// JSDoc trees (both lazy in TS and eager for @see/@link/JS), JSDoc diagnostics
// in JS files, and JS JSDoc import("...") references via GetNodeAtPosition.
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
		ast.KindRegularExpressionLiteral, ast.KindNoSubstitutionTemplateLiteral,
		ast.KindJSDocText, ast.KindJSDocLink, ast.KindJSDocLinkCode, ast.KindJSDocLinkPlain:
		return true
	}
	return false
}

func dump(n *ast.Node, depth int) {
	text := ""
	if hasText(n.Kind) {
		text = " |" + strings.ReplaceAll(n.Text(), "\n", "\\n") + "|"
	}
	fmt.Printf("%s%s [%d,%d] %d%s\n", strings.Repeat("  ", depth), n.Kind.String(), n.Pos(), n.End(), n.Flags, text)
	n.ForEachChild(func(c *ast.Node) bool {
		dump(c, depth+1)
		return false
	})
}

func dumpNodeJSDoc(file *ast.SourceFile, n *ast.Node) {
	if jsdocs := n.JSDoc(file); len(jsdocs) > 0 {
		fmt.Printf("node %s [%d,%d] flags=%d\n", n.Kind.String(), n.Pos(), n.End(), n.Flags)
		for _, j := range jsdocs {
			dump(j, 1)
		}
	}
	n.ForEachChild(func(c *ast.Node) bool {
		dumpNodeJSDoc(file, c)
		return false
	})
}

type jsdocCase struct {
	name       string
	fileName   string
	scriptKind core.ScriptKind
	text       string
}

func main() {
	cases := []jsdocCase{
		{
			name:       "ts basic comment and links",
			fileName:   "/links.ts",
			scriptKind: core.ScriptKindTS,
			text:       "/**\n * Summary with {@link Foo.Bar label} and {@linkcode Baz#qux} and {@linkplain Qux}.\n * ```ts\n * @notATag {string}\n * ```\n * @see Foo.Bar see text\n * @see https://example.com\n * @deprecated use something else\n */\nfunction f() {}\n",
		},
		{
			name:       "ts params returns throws this",
			fileName:   "/params.ts",
			scriptKind: core.ScriptKindTS,
			text:       "/**\n * @this {MyThis}\n * @param {string} a first\n * @param {number} [b=42] optional\n * @param {Object} opts options\n * @param {string} opts.x nested x\n * @param {boolean} [opts.y] nested y\n * @returns {Promise<void>} result\n * @throws {Error} boom\n */\nfunction g(a: string, b: number, opts: any) {}\n",
		},
		{
			name:       "ts typedef callback overload template",
			fileName:   "/typedef.ts",
			scriptKind: core.ScriptKindTS,
			text:       "/**\n * @template {object} T, [U=string]\n * @typedef {Object} MyNS.MyType\n * @property {T} a prop a\n * @property {U} [b] prop b\n */\nconst x = 1;\n/**\n * @callback MyCb\n * @param {string} s\n * @returns {number}\n */\nconst y = 2;\n/**\n * @overload\n * @param {number} n\n * @returns {string}\n */\nfunction h(n: any) { return n; }\n",
		},
		{
			name:       "ts class tags satisfies import unknown",
			fileName:   "/class.ts",
			scriptKind: core.ScriptKindTS,
			text:       "/**\n * @import { Foo } from \"./foo\"\n * @extends {Base<string>}\n * @implements {Iface<number>}\n * @public\n * @private\n * @protected\n * @readonly\n * @override\n * @satisfies {Record<string, number>}\n * @customTag some text\n */\nclass C {}\n",
		},
		{
			name:       "js diagnostics and jsdoc import ref",
			fileName:   "/diag.js",
			scriptKind: core.ScriptKindJS,
			text:       "/**\n * @type {import(\"from-jsdoc\").Foo}\n * @type {number}\n * @returns {string}\n * @returns {number}\n */\nfunction j() {}\n",
		},
	}

	for _, tc := range cases {
		fmt.Printf("=== %s\n", tc.name)
		opts := ast.SourceFileParseOptions{FileName: tspath.RootedFilePath(tc.fileName)}
		file := parser.ParseSourceFile(opts, tc.text, tc.scriptKind)
		if tc.scriptKind == core.ScriptKindTS {
			dumpNodeJSDoc(file, file.AsNode())
		} else {
			for _, d := range file.JSDocDiagnostics() {
				fmt.Printf("jsdoc_error %d [%d,%d) %s\n", d.Code(), d.Pos(), d.End(), d.Localize(locale.Default))
			}
			for _, imp := range file.Imports() {
				fmt.Printf("import %s [%d,%d] |%s|\n", imp.Kind.String(), imp.Pos(), imp.End(), imp.Text())
			}
		}
	}
}
