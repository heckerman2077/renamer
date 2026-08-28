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
// parsedType == expanded: indicates that this element should be expanded, the expansion should be handled by the Restruct.RestructString method
// parsedType == literal: indicates that this element is a literal string in the template, and should not be expanded
type parsedType int

const (
	expanded parsedType = -1
	literal  parsedType = -2
)

type parsedTemplateElem struct {
	value    string
	elemType parsedType

	// below are options for expand values
	// the syntax is {key:option1:option2...}
	expandOpts expandOptions
}

// simple operations on expand values
type expandOptions struct {
	// indicates if any option is set
	set bool

	// offset is the numeric value to add to the expand value
	// a negative value here will act as a subtraction operation
	// option syntax: {key:o[number]}
	// 'o' for offset
	// or you can think of 'o' as a variable holding your expand value
	// e.g. if {key} expands to 5:
	//      {key:o+1} -> 6
	//      {key:o-2} -> 3
	//      {key:o-7} -> -2
	offset int

	// will pad the expand value to at least this length
	// option syntax: {key:pad[number]}
	// e.g. {key:pad=3}
	// {key}  {key:pad=3}
	// 1         001
	// 10        010
	// 100       100
	// 1000      1000
	padToLength int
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
				parsedTemplate = append(parsedTemplate, parsedTemplateElem{value: builder.String(), elemType: literal})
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
			} else {
				// empty braces
				return nil, errors.New("invalid syntax: empty braces '{}'")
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
		parsedTemplate = append(parsedTemplate, parsedTemplateElem{value: builder.String(), elemType: literal})
		builder.Reset()
	}
	return parsedTemplate, nil
}

// input is the string value within braces
// this function parses it and returns the corresponding parsedTemplateElem
func parseExpandedString(s string) (parsedTemplateElem, error) {
	if len(s) == 0 {
		return parsedTemplateElem{}, errors.New("invalid syntax: empty braces '{}'")
	}

	// check of expand options {key:option1:option2...}
	key, expandOpts, err := parseExpandOptions(s)
	if err != nil {
		return parsedTemplateElem{}, err
	}

	captureGroupIndex, err := strconv.Atoi(key)
	if err != nil {
		// element non-numeric, which is a non-capture group expanded string
		return parsedTemplateElem{value: key, elemType: expanded, expandOpts: expandOpts}, nil
	}

	if captureGroupIndex < 0 {
		return parsedTemplateElem{}, fmt.Errorf("invalid syntax: negative capture group reference {%d}", captureGroupIndex)
	}

	// element is numeric, which references a capture group
	return parsedTemplateElem{value: "", elemType: parsedType(captureGroupIndex), expandOpts: expandOpts}, nil
}

// argument s must not be the empty string ""
func parseExpandOptions(s string) (key string, expandOpts expandOptions, err error) {
	splits := strings.Split(s, ":")
	// should always return at least the key
	key = splits[0]

	if len(splits) == 1 {
		// no options provided
		return key, expandOptions{}, nil
	}

	expandOpts.set = true
	// the option string must be ascii characters so direct byte indexing is used instead of counting codepoints
	for _, option := range splits[1:] {
		if len(option) > 2 && (option[:2] == "o+" || option[:2] == "o-") {
			// offset option
			offset, err := strconv.Atoi(option[1:])
			if err != nil {
				return "", expandOptions{}, fmt.Errorf("{%s} error parsing expand option '%s': cannot convert to integer", s, option)
			}
			expandOpts.offset = offset

		} else if len(option) > 4 && option[:4] == "pad=" {
			// padding option
			padToLength, err := strconv.Atoi(option[4:])
			if err == nil && padToLength < 1 {
				return "", expandOptions{}, fmt.Errorf("{%s} option '%s': pad length must be positive", s, option)
			}
			if err != nil {
				return "", expandOptions{}, fmt.Errorf("{%s} error parsing expand option '%s': cannot convert to integer", s, option)
			}
			expandOpts.padToLength = padToLength
		} else {
			return "", expandOptions{}, fmt.Errorf("{%s} unknown option: '%s'", s, option)
		}
	}

	return key, expandOpts, nil
}
