package restruct

import "fmt"

// Errors defined in this file are special non-fatal errors that the caller can check for
// and may choose to handle accordingly, see the specific errors for details fo each one
// other errors returned in this package are fatal errors, its caller should abort immediately in most cases

// REMatchingError indicates that the regular expression cannot fully match the input string
type REMatchingError struct {
	re    string
	input string
}

func (e REMatchingError) Error() string {
	return fmt.Sprintf("the regular expression %s does not fully match input string: %s", e.re, e.input)
}

// ExpandValueNotFoundError indicates that the expand value in the template cannot be found
type ExpandValueNotFoundError struct {
	ExpandKey string
}

func (e ExpandValueNotFoundError) Error() string {
	return fmt.Sprintf("{%s} expand value not found", e.ExpandKey)
}
