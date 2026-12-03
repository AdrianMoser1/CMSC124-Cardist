package evaluator

import (
	"cardist/scanner"
	"strings"
)

func (e *Evaluator) interpolate(template scanner.InterpolatedString) string {
	var result strings.Builder
	end := 0
	for _, part := range template.Substitutions {
		result.WriteString(template.Text[end:part.Start])
		result.WriteString(FormatValue(e.env.Get(part.Name)))
		end = part.End
	}
	result.WriteString(template.Text[end:])
	return result.String()
}
