// What test/parser_references.egg must print, from the Go code it ports:
// Imports, ModuleAugmentations, AmbientModuleNames, and
// UsesUriStyleNodeCoreModules collected by collectExternalModuleReferences.
package main

import (
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/core"
	"github.com/microsoft/TypeScript/tsc/internal/parser"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

type refCase struct {
	name       string
	fileName   string
	scriptKind core.ScriptKind
	text       string
}

func main() {
	cases := []refCase{
		{
			name:       "static imports and re-exports",
			fileName:   "/a.ts",
			scriptKind: core.ScriptKindTS,
			text:       "import \"a\";\nimport x from \"b\";\nexport { x } from \"c\";\nexport * from \"d\";\nimport e = require(\"e\");\nimport q = A.B;\nexport { x };\nimport \"\";\n",
		},
		{
			name:       "node core unprefixed",
			fileName:   "/unprefixed.ts",
			scriptKind: core.ScriptKindTS,
			text:       "import fs from \"fs\";\n",
		},
		{
			name:       "node core prefixed",
			fileName:   "/prefixed.ts",
			scriptKind: core.ScriptKindTS,
			text:       "import fs from \"node:fs\";\n",
		},
		{
			name:       "node core prefixed overrides unprefixed",
			fileName:   "/override.ts",
			scriptKind: core.ScriptKindTS,
			text:       "import path from \"path\";\nimport fs from \"node:fs\";\n",
		},
		{
			name:       "node core unprefixed after prefixed",
			fileName:   "/after.ts",
			scriptKind: core.ScriptKindTS,
			text:       "import fs from \"node:fs\";\nimport path from \"path\";\n",
		},
		{
			name:       "node core exclusively prefixed",
			fileName:   "/excl.ts",
			scriptKind: core.ScriptKindTS,
			text:       "import t from \"node:test\";\n",
		},
		{
			name:       "node core exclusively prefixed then unprefixed",
			fileName:   "/excl_unprefixed.ts",
			scriptKind: core.ScriptKindTS,
			text:       "import t from \"node:test\";\nimport fs from \"fs\";\n",
		},
		{
			name:       "node core in dts",
			fileName:   "/core.d.ts",
			scriptKind: core.ScriptKindTS,
			text:       "import fs from \"node:fs\";\n",
		},
		{
			name:       "ambient module and nested",
			fileName:   "/ambient.ts",
			scriptKind: core.ScriptKindTS,
			text:       "declare module \"foo\" {\n  import a from \"bar\";\n  import b from \"./rel\";\n  declare module \"aug\" {}\n  declare module \"./rel-aug\" {}\n}\n",
		},
		{
			name:       "external module augmentations",
			fileName:   "/aug.ts",
			scriptKind: core.ScriptKindTS,
			text:       "export {};\ndeclare module \"foo\" {}\ndeclare module \"./local\" {}\ndeclare global { var x: number; }\n",
		},
		{
			name:       "dts ambient module without declare",
			fileName:   "/amb.d.ts",
			scriptKind: core.ScriptKindTS,
			text:       "module \"foo\" {\n  import a from \"bar\";\n}\n",
		},
		{
			name:       "non-ambient module and namespace",
			fileName:   "/non_amb.ts",
			scriptKind: core.ScriptKindTS,
			text:       "module \"foo\" {}\ndeclare namespace Foo {}\n",
		},
		{
			name:       "dynamic imports and import types",
			fileName:   "/dyn.ts",
			scriptKind: core.ScriptKindTS,
			text:       "// import(\"comment\")\nconst s = \"import('str')\";\nconst a = import(\"dyn\");\nconst b = import(`tpl`);\nconst c = import(x);\nconst d = import(`a${1}`);\nconst e = import.defer(\"def\");\nconst f = import.source(\"src\");\nconst m = import.meta;\ntype T = import(\"ty\");\n",
		},
		{
			name:       "js require and dynamic import",
			fileName:   "/cjs.js",
			scriptKind: core.ScriptKindJS,
			text:       "const a = require(\"cjs\");\nconst b = require(`tpl-cjs`);\nconst c = require(x);\nconst d = require(\"a\", \"b\");\nconst e = foo.require(\"no\");\nconst f = import(\"dyn-js\");\nconst m = import.meta;\n",
		},
	}

	for _, tc := range cases {
		fmt.Printf("=== %s\n", tc.name)
		opts := ast.SourceFileParseOptions{FileName: tspath.RootedFilePath(tc.fileName)}
		file := parser.ParseSourceFile(opts, tc.text, tc.scriptKind)
		fmt.Printf("usesUriStyle=%d\n", file.UsesUriStyleNodeCoreModules)
		for _, imp := range file.Imports() {
			fmt.Printf("import %s [%d,%d] |%s|\n", imp.Kind.String(), imp.Pos(), imp.End(), imp.Text())
		}
		for _, aug := range file.ModuleAugmentations {
			fmt.Printf("augmentation %s [%d,%d] |%s|\n", aug.Kind.String(), aug.Pos(), aug.End(), aug.Text())
		}
		for _, name := range file.AmbientModuleNames {
			fmt.Printf("ambient |%s|\n", name)
		}
	}
}
