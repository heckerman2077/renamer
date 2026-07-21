package restruct

import (
	"fmt"
	"strings"
)

// REMatchingError is a non-fatal error, unlike other returned errors
// this error indicates that the regular expression cannot fully match the input string
// the handler of this error may choose to move on to the next input or abort the operation
type REMatchingError struct {
	re    string
	input string
}

func (e REMatchingError) Error() string {
	return fmt.Sprintf("the regular expression %s does not fully match input string: %s", e.re, e.input)
}

func (r Restruct) RestructString(input string, expandValues map[string]string) (string, error) {
	// used to accumulate the final return string
	var builder strings.Builder

	// slice storing the capture group indices
	matches := r.re.FindStringSubmatchIndex(input)

	if matches == nil || matches[1] != len(input) {
		// could not fully match regular expresion with input
		return "", REMatchingError{r.re.String(), input}
	}

	// this is the number of capture groups, indexed through [1, maxCaptureGroup] inclusive
	maxCaptureGroup := len(matches)/2 - 1

	for _, elem := range r.parsedTemplate {
		if elem.parsedType >= 0 {
			// expand to capture group
			// capture group number is stored in parsedTemplateElem.parsedType

			captureGroupIndex := elem.parsedType
			if captureGroupIndex > maxCaptureGroup {
				return "", fmt.Errorf("this capture group is invalid: {%d}, valid bounds: minimum = 0, maximum = %d", captureGroupIndex, maxCaptureGroup)
			}

			// argument to WriteString is the concrete string value of the capture group
			// for details of what this is doing, check the go stdlib regexp package FindStringSubmatchIndex function
			builder.WriteString(input[matches[2*captureGroupIndex]:matches[2*captureGroupIndex+1]])
			// builder.WriteString(matches[captureGroupIndex])
		}

		if elem.parsedType == -1 {
			// this is a non-capture group expanded value
			// first check if there is a corresponding value in expandValues map[string]string
			// this can override capture groups
			if expandValues != nil {
				expandedValue, ok := expandValues[elem.value]
				if ok {
					builder.WriteString(expandedValue)
					continue
				}
			}

			// value not found in expandValues map[string]string
			return "", fmt.Errorf("this value in the template cannot be expanded: {%s}", elem.value)
		}

		// elem.parsedType <= -1
		// this template value is a fixed string
		builder.WriteString(elem.value)
	}
	return builder.String(), nil
}
