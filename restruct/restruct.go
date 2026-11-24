package restruct

import (
	"strings"
)

func (r Restruct) RestructString(input string, expandValues map[string]string) (string, error) {
	// used to accumulate the final return string
	var builder strings.Builder

	// slice storing the capture group indices
	matches := r.re.FindStringSubmatchIndex(input)

	// matches must not be nil and the first match must be the entire input string
	if matches == nil || matches[0] != 0 || matches[1] != len(input) {
		// could not fully match regular expresion with input
		return "", ErrREMatching{r.re.String(), input}
	}

	// this is the number of capture groups, indexed through [1, maxCaptureGroup] inclusive
	maxCaptureGroup := len(matches)/2 - 1

	for _, elem := range r.parsedTemplate {
		if elem.elemType >= 0 {
			// expand to capture group
			// capture group number is stored in parsedTemplateElem.parsedType

			captureGroupIndex := int(elem.elemType)
			if captureGroupIndex > maxCaptureGroup {
				return "", ErrCaptureGroupIndexOutOfBounds{captureGroupIndex, maxCaptureGroup}
			}

			// argument to WriteString is the concrete string value of the capture group
			// for details of what this is doing, check the go stdlib regexp package FindStringSubmatchIndex function
			expandedValue := input[matches[2*captureGroupIndex]:matches[2*captureGroupIndex+1]]
			builder.WriteString(applyOptions(expandedValue, elem.expandOpts))
			// builder.WriteString(matches[captureGroupIndex])
		}

		if elem.elemType == expanded {
			// this is a non-capture group expanded value
			if expandValues == nil {
				return "", ErrExpandValueMapIsNil{elem.value}
			}
			expandedValue, ok := expandValues[elem.value]
			if ok {
				builder.WriteString(applyOptions(expandedValue, elem.expandOpts))
				continue
			}

			// value not found in expandValues map[string]string
			return "", ErrExpandValueNotFound{elem.value}
		}

		// elem.parsedType == literal
		// this template value is a fixed string
		builder.WriteString(applyOptions(elem.value, elem.expandOpts))
	}
	return builder.String(), nil
}
