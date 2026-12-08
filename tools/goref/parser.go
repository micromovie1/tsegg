// What test/parser.egg must print, from the Go code it ports: the trees and
// diagnostics parser.ParseSourceFile gives for test/parser_cases.txt.
package main

import (
	"fmt"
	"os"
	"slices"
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

func main() {
	data, err := os.ReadFile("../../test/parser_cases.txt")
	if err != nil {
		panic(err)
	}
	for _, c := range strings.Split("\n"+string(data), "\n=== ")[1:] {
		name, text, _ := strings.Cut(c, "\n")
		fmt.Printf("=== %s\n", name)
		// A case named "tsx ..." is a .tsx file, where JSX parses, and one
		// named "js ..." a .js file.
		ext, scriptKind := ".ts", core.ScriptKindTS
		if strings.HasPrefix(name, "tsx ") {
			ext, scriptKind = ".tsx", core.ScriptKindTSX
		} else if strings.HasPrefix(name, "js ") {
			ext, scriptKind = ".js", core.ScriptKindJS
		}
		opts := ast.SourceFileParseOptions{FileName: tspath.RootedFilePath("/" + strings.ReplaceAll(name, " ", "_") + ext)}
		file := parser.ParseSourceFile(opts, text, scriptKind)
		dump(file.AsNode(), 0)
		for _, d := range file.Diagnostics() {
			fmt.Printf("error %d [%d,%d) %s\n", d.Code(), d.Pos(), d.End(), d.Localize(locale.Default))
			for _, r := range d.RelatedInformation() {
				fmt.Printf("  related %d [%d,%d) %s\n", r.Code(), r.Pos(), r.End(), r.Localize(locale.Default))
			}
		}
		for _, d := range file.JSDiagnostics() {
			fmt.Printf("jserror %d [%d,%d) %s\n", d.Code(), d.Pos(), d.End(), d.Localize(locale.Default))
			for _, r := range d.RelatedInformation() {
				fmt.Printf("  related %d [%d,%d) %s\n", r.Code(), r.Pos(), r.End(), r.Localize(locale.Default))
			}
		}
		for _, d := range file.CommentDirectives {
			fmt.Printf("directive %d [%d,%d)\n", d.Kind, d.Loc.Pos(), d.Loc.End())
		}
		for _, pr := range file.Pragmas {
			fmt.Printf("pragma %s [%d,%d)", pr.Name, pr.Pos(), pr.End())
			names := make([]string, 0, len(pr.Args))
			for name := range pr.Args {
				names = append(names, name)
			}
			slices.Sort(names)
			for _, name := range names {
				arg := pr.Args[name]
				fmt.Printf(" %s=%q [%d,%d)", name, arg.Value, arg.Pos(), arg.End())
			}
			fmt.Println()
		}
		printRefs := func(what string, refs []*ast.FileReference) {
			for _, r := range refs {
				fmt.Printf("%s %q [%d,%d) mode=%d preserve=%t\n", what, r.FileName, r.Pos(), r.End(), r.ResolutionMode, r.Preserve)
			}
		}
		printRefs("path", file.ReferencedFiles)
		printRefs("types", file.TypeReferenceDirectives)
		printRefs("lib", file.LibReferenceDirectives)
		if d := file.CheckJsDirective; d != nil {
			fmt.Printf("checkJs %t [%d,%d)\n", d.Enabled, d.Range.Pos(), d.Range.End())
		}
		fmt.Printf("nodes=%d identifiers=%d\n", file.NodeCount, file.IdentifierCount)
	}
}
