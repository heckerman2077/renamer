package restruct

import (
	"errors"
	"fmt"
)

var (
	errSyntaxDoubleOpeningBraces     = errors.New("template syntax error: second '{' without closing '}'")
	errSyntaxClosingBraceWithoutOpen = errors.New("template syntax error: encountered '}' without opening '{'")
	errSyntaxEmptyBraces             = errors.New("template syntax error: empty braces '{}'")
	errSyntaxMissingClosingBrace     = errors.New("template syntax error: missing closing '}'")
)

type errNegativeCaptureGroup struct {
	captureGroupIndex int
}

func (e errNegativeCaptureGroup) Error() string {
	return fmt.Sprintf("template error: negative capture group reference {%d}", e.captureGroupIndex)
}

type errOptionArgNonNumeric struct {
	expandStr string
	option    string
}

func (e errOptionArgNonNumeric) Error() string {
	return fmt.Sprintf("template option error: {%s} option '%s': argument non-numeric", e.expandStr, e.option)
}

type errOptionNonPositivePad struct {
	expandStr string
	option    string
}

func (e errOptionNonPositivePad) Error() string {
	return fmt.Sprintf("template option error: {%s} option '%s': pad length must not positive", e.expandStr, e.option)
}

type errOptionUnknown struct {
	expandStr string
	option    string
}

func (e errOptionUnknown) Error() string {
	return fmt.Sprintf("template option error: {%s} option '%s': unknown option", e.expandStr, e.option)
}
