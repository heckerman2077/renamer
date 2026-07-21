package restruct

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// a parsed template is a slice of this struct, i.e. []parsedTemplateElem
// value is the string value of that parsed element
// parsedType indicate the type of this element:
// parsedType >= 0: indicates that this element expands to the capture group of the value of parsedType
//
//	e.g. if parsedType == 3, this template element should be expanded to capture group 3
//	in this case, the value member of this struct will be the empty string "", as there is no point in storing "3"
//
// parsedType == -1: indicates that this element should be expanded, the expansion should be handled by the Restruct.RestructString method
// parsedType < -1: indicates that this element is a literal string in the template, and should not be expanded
type parsedTemplateElem struct {
	value      string
	parsedType int

	// a planned feature to augment the expanded value
	// do stuff like simple arithmetic on numeric values
	// have not fully decided on the syntax, but the basic structure is a list of colon ':' delimited list
	// e.g. {val_to_expand:augment1:augment2}
	// augments []string
}

// parseTemplate splits the template into a slice of strings based on braces (not escaped with backslash)
// and marks which element needs to be expanded (i.e. those within braces) in the toBeExpanded slice
func parseTemplate(template string) (parsedTemplate []parsedTemplateElem, e error) {
	var builder strings.Builder
	withinBraces := false
	isEscaped := false
	for _, runeValue := range template {
		// for debugging
		// fmt.Printf("%q\n", runeValue)

		// isEscaped == true: the current rune should be written regardless of special meaning
		// isEscaped must be checked before anything else
		if isEscaped {
			builder.WriteRune(runeValue)
			isEscaped = false
			continue
		}
		// escape the next rune if a backslash is encountered
		// looks confusing but this checks if the rune value is U+005C '\' single backslash but it must be esccaped syntatically
		if runeValue == '\\' {
			isEscaped = true
			continue
		}

		// handles the withinBraces boolean and getting the string from string builder
		// returns immediately if invalid syntax is detected, like '{{}'
		if runeValue == '{' {
			if withinBraces {
				return nil, errors.New("invalid syntax: second '{' without closing '}'")
			}
			// end of string outside braces, i.e. template string literal
			// append the accumulated string if it is not empty
			if builder.Len() != 0 {
				// parsedType < -1: template string literal
				parsedTemplate = append(parsedTemplate, parsedTemplateElem{builder.String(), -2})
				builder.Reset()
			}
			withinBraces = true
			continue
		}
		if runeValue == '}' {
			if !withinBraces {
				return nil, errors.New("invalid syntax: encountered '}' without opening '{'")
			}
			// end of string within braces
			// append the accumulated string if it is not empty
			if builder.Len() != 0 {
				elem, err := parseExpandedString(builder.String())
				if err != nil {
					return nil, err
				}
				parsedTemplate = append(parsedTemplate, elem)
				builder.Reset()
			}
			withinBraces = false
			continue
		}

		builder.WriteRune(runeValue)
	}

	if withinBraces {
		// withBraces being true here means that there is an opening '{' not closed
		return nil, errors.New("invalid syntax: missing closing '}'")
	}
	if builder.Len() != 0 {
		// the template is terminated with a template string literal
		parsedTemplate = append(parsedTemplate, parsedTemplateElem{builder.String(), -2})
		builder.Reset()
	}
	return parsedTemplate, nil
}

// input is the string value within braces
// this function parses it and returns the corresponding parsedTemplateElem
func parseExpandedString(s string) (parsedTemplateElem, error) {
	captureGroupIndex, err := strconv.Atoi(s)
	if err != nil {
		// element non-numeric, which is a non-capture group expanded string
		return parsedTemplateElem{s, -1}, nil
	}

	if captureGroupIndex < 0 {
		return parsedTemplateElem{}, fmt.Errorf("invalid syntax: negative capture group reference {%d}", captureGroupIndex)
	}

	// element is numeric, which references a capture group
	return parsedTemplateElem{"", captureGroupIndex}, nil
}
