package restruct

import "fmt"

// Errors defined in this file are special non-fatal errors that the caller can check for
// and may choose to handle accordingly, see the specific errors for details fo each one
// other errors returned in this package are fatal errors, its caller should abort immediately in most cases

// ErrREMatching indicates that the regular expression cannot fully match the input string
type ErrREMatching struct {
	RE    string
	Input string
}

func (e ErrREMatching) Error() string {
	return fmt.Sprintf("error: the regular expression '%s' does not fully match input string: '%s'", e.RE, e.Input)
}

type ErrExpandValueNotFound struct {
	ExpandStr string
}

func (e ErrExpandValueNotFound) Error() string {
	return fmt.Sprintf("error: expand value for {%s} not found", e.ExpandStr)
}

type ErrExpandValueMapIsNil struct {
	ExpandStr string
}

func (e ErrExpandValueMapIsNil) Error() string {
	return fmt.Sprintf("error: attempted to expand {%s}, but the provided expandValues map is nil", e.ExpandStr)
}

type ErrCaptureGroupIndexOutOfBounds struct {
	CaptureGroupIndex int
	UpperBound        int
}

func (e ErrCaptureGroupIndexOutOfBounds) Error() string {
	return fmt.Sprintf("error: capture group index {%d} is out of bounds, valid bounds: [0, %d] inclusive", e.CaptureGroupIndex, e.UpperBound)
}
