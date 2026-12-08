// What test/parser_isolated_entity_name.egg must print, from the Go code it
// ports: the tree parser.ParseIsolatedEntityName gives for each text, or nil.
package main

import (
	"fmt"
	"strings"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
	"github.com/microsoft/TypeScript/tsc/internal/parser"
)

func dump(n *ast.Node, depth int) {
	text := ""
	if n.Kind == ast.KindIdentifier || n.Kind == ast.KindPrivateIdentifier {
		text = " |" + n.Text() + "|"
	}
	fmt.Printf("%s%s [%d,%d] %d%s\n", strings.Repeat("  ", depth), n.Kind.String(), n.Pos(), n.End(), n.Flags, text)
	n.ForEachChild(func(c *ast.Node) bool {
		dump(c, depth+1)
		return false
	})
}

func main() {
	for _, text := range []string{"a", "a.b.c", "  a . b  ", "this.x", "default.if", "a.", "a b", "", "1", "a.#b", "a.b;"} {
		fmt.Printf("=== %q\n", text)
		if name := parser.ParseIsolatedEntityName(text); name != nil {
			dump(name, 0)
		} else {
			fmt.Println("nil")
		}
	}
}
