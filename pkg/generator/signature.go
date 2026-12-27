package generator

import (
	"fmt"
	"strings"

	"github.com/vektah/gqlparser/v2/ast"

	"github.com/bovinemagnet/graphqls-to-asciidoc/pkg/parser"
)

// operationSignature keeps the language injection adjacent to the source
// attribute so IntelliJ can wrap each field in its GraphQL root type.
func operationSignature(root string, field *ast.FieldDefinition, definitions map[string]*ast.Definition) string {
	var b strings.Builder
	fmt.Fprintf(&b, ".%s: %s\n", strings.ToLower(root), field.Name)
	fmt.Fprintf(&b, "// language=graphql prefix=\"type %s {\" suffix=\"}\"\n", root)
	fmt.Fprintln(&b, "[source, graphql]")
	fmt.Fprintln(&b, "----")
	b.WriteString(field.Name)

	// Empty argument lists are invalid in GraphQL. Keep AsciiDoc callouts
	// inside GraphQL comments so the injected field parses as SDL.
	if len(field.Arguments) > 0 {
		b.WriteString("(\n")
		for i, arg := range field.Arguments {
			argType := parser.ProcessTypeNameForSignature(arg.Type.String(), definitions)
			fmt.Fprintf(&b, "  %s: %s%s", arg.Name, argType, formatDefaultValue(arg.DefaultValue))
			if i < len(field.Arguments)-1 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, " # <%d>\n", i+1)
		}
		b.WriteByte(')')
	}
	fmt.Fprintf(&b, ": %s # <%d>\n----", parser.ProcessTypeNameForSignature(field.Type.String(), definitions), len(field.Arguments)+1)
	return b.String()
}
