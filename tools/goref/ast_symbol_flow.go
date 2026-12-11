// What test/ast_symbol_flow.egg must print, from the Go code it ports:
// SymbolFlags, CheckFlags, FlowFlags, internal symbol name escaping, and
// Symbol / FlowNode behavior.
package main

import (
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/ast"
)

func main() {
	fmt.Printf("SymbolFlagsAll=%d\n", ast.SymbolFlagsAll)
	fmt.Printf("SymbolFlagsValue=%d\n", ast.SymbolFlagsValue)
	fmt.Printf("SymbolFlagsType=%d\n", ast.SymbolFlagsType)
	fmt.Printf("SymbolFlagsFunctionScopedVariableExcludes=%d\n", ast.SymbolFlagsFunctionScopedVariableExcludes)
	fmt.Printf("SymbolFlagsClassExcludes=%d\n", ast.SymbolFlagsClassExcludes)
	fmt.Printf("SymbolFlagsInterfaceExcludes=%d\n", ast.SymbolFlagsInterfaceExcludes)
	fmt.Printf("SymbolFlagsValueModuleExcludes=%d\n", ast.SymbolFlagsValueModuleExcludes)
	fmt.Printf("SymbolFlagsExportDoesNotSupportDefaultModifier=%d\n", ast.SymbolFlagsExportDoesNotSupportDefaultModifier)
	fmt.Printf("CheckFlagsSynthetic=%d\n", ast.CheckFlagsSynthetic)
	fmt.Printf("CheckFlagsPartial=%d\n", ast.CheckFlagsPartial)
	fmt.Printf("FlowFlagsLabel=%d\n", ast.FlowFlagsLabel)
	fmt.Printf("FlowFlagsCondition=%d\n", ast.FlowFlagsCondition)

	for _, name := range []string{
		"foo",
		"__foo",
		"___bar",
		ast.InternalSymbolNameCall,
		ast.InternalSymbolNameDefault,
		ast.InternalSymbolNameExportEquals,
		ast.InternalSymbolNamePrefix + "a" + ast.InternalSymbolNamePrefix + "b",
	} {
		fmt.Printf("esc |%s| |%s| |%s|\n",
			ast.EscapeAllInternalSymbolNames(name),
			ast.EscapeInternalSymbolName(name),
			ast.EscapeSymbolName(name),
		)
	}

	s1 := ast.NewSymbol()
	s1.SetFlags(ast.SymbolFlagsFunction)
	s1.SetName("fn")
	s2 := ast.NewSymbol()
	s2.SetFlags(ast.SymbolFlagsValueModule)
	s2.SetName("fn")
	var extra ast.SymbolExtraArena
	s1.SetExportSymbol(s2, &extra)
	fmt.Printf("combined=%d\n", s1.CombinedLocalAndExportSymbolFlags())

	s3 := ast.NewSymbol()
	s3.SetFlags(ast.SymbolFlagsValueModule)
	s3.SetName("\"my-mod\"")
	fmt.Printf("isExternalModule=%t\n", s3.IsExternalModule())

	s4 := ast.NewSymbol()
	s4.SetFlags(ast.SymbolFlagsValueModule)
	s4.SetName("MyNS")
	fmt.Printf("isExternalModuleNS=%t\n", s4.IsExternalModule())

	s5 := ast.NewSymbol()
	s5.SetSymbolData(s1)
	s5.SetFlags(ast.SymbolFlagsAlias)
	fmt.Printf("sharedName=%s s1Flags=%d s5Flags=%d\n", s5.Name(), s1.Flags(), s5.Flags())

	sc := ast.NewFlowSwitchClauseData(nil, 2, 2)
	fmt.Printf("switchEmpty=%t\n", sc.AsFlowSwitchClauseData().IsEmpty())
	sc2 := ast.NewFlowSwitchClauseData(nil, 1, 3)
	fmt.Printf("switchNonEmpty=%t\n", sc2.AsFlowSwitchClauseData().IsEmpty())
}
