package restruct

import (
	"errors"
	"strings"
)

// parseTemplate splits the template into a slice of strings based on braces (not escaped with backslash)
// and marks which element needs to be expanded (i.e. those within braces) in the toBeExpanded slice
func parseTemplate(template string) (parsed []string, toBeExpanded []bool, e error) {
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
		// looks confusing but this checks if the rune value is a single backslash '\' but it must be esccaped syntatically
		if runeValue == '\\' {
			isEscaped = true
			continue
		}

		// handles the withinBraces boolean and getting the string from string builder
		// returns immediately if invalid syntax is detected, like '{{}'
		if runeValue == '{' {
			if withinBraces {
				return nil, nil, errors.New("invalid syntax: second '{' without closing '}'")
			}
			// end of string outside braces
			// append the accumulated string if it is not empty
			if builder.Len() != 0 {
				parsed = append(parsed, builder.String())
				builder.Reset()
				toBeExpanded = append(toBeExpanded, false)
			}
			withinBraces = true
			continue
		}
		if runeValue == '}' {
			if !withinBraces {
				return nil, nil, errors.New("invalid syntax: encountered '}' without opening '{'")
			}
			// end of string within braces
			// append the accumulated string if it is not empty
			if builder.Len() != 0 {
				parsed = append(parsed, builder.String())
				builder.Reset()
				toBeExpanded = append(toBeExpanded, true)
			}
			withinBraces = false
			continue
		}

		builder.WriteRune(runeValue)
	}

	if withinBraces {
		// withBraces being true here means that there is an opening '{' not closed
		return nil, nil, errors.New("invalid syntax: missing closing '}'")
	}
	if builder.Len() != 0 {
		// the template is terminated with a string outside braces
		parsed = append(parsed, builder.String())
		builder.Reset()
		toBeExpanded = append(toBeExpanded, false)
	}
	return parsed, toBeExpanded, nil
}
