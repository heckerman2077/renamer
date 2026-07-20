package restruct

import (
	"slices"
	"testing"
)

func TestHappyParseTemplate(t *testing.T) {
	testCases := map[string]struct {
		input                string
		expectedParsed       []string
		expectedToBeExpanded []bool
	}{
		"basic": {
			input:                "first{second}third{forth}fifth",
			expectedParsed:       []string{"first", "second", "third", "forth", "fifth"},
			expectedToBeExpanded: []bool{false, true, false, true, false},
		},
		"empty": {
			input:                "",
			expectedParsed:       nil,
			expectedToBeExpanded: nil,
		},
		"only expanded part": {
			input:                "{1}{2}{3}",
			expectedParsed:       []string{"1", "2", "3"},
			expectedToBeExpanded: []bool{true, true, true},
		},
		"only fixed part": {
			// probably wouldn't want this as real input for renamer but anyway
			input:                "something",
			expectedParsed:       []string{"something"},
			expectedToBeExpanded: []bool{false},
		},
		"non-escaped, empty braces should be ignored": {
			input:                "hi{}{end}",
			expectedParsed:       []string{"hi", "end"},
			expectedToBeExpanded: []bool{false, true},
		},
		"escaping backslashes": {
			input:                `\\{\\}`,
			expectedParsed:       []string{`\`, `\`},
			expectedToBeExpanded: []bool{false, true},
		},
		"escaping braces": {
			input:                `\{this is escaped\}{\{this is also escaped but within braces\}}`,
			expectedParsed:       []string{"{this is escaped}", "{this is also escaped but within braces}"},
			expectedToBeExpanded: []bool{false, true},
		},
		"any character after a single backslash should be treated literally": {
			// even for non-special characters, aka other than braces and the backslash itself
			// this means you can put single backslahes before regular characters and the backslash will be ignored
			input:                `\fi\rst{\s\ec\o\nd}t\hird{fo\rt\h}fi\fth`,
			expectedParsed:       []string{"first", "second", "third", "forth", "fifth"},
			expectedToBeExpanded: []bool{false, true, false, true, false},
		},
	}

	for name, testCase := range testCases {
		actualParsed, actualToBeExpanded, err := parseTemplate(testCase.input)
		if err != nil {
			t.Errorf("test %v: should not get error: %v", name, err)
		}
		if !slices.Equal(testCase.expectedParsed, actualParsed) || !slices.Equal(testCase.expectedToBeExpanded, actualToBeExpanded) {
			t.Logf("test %v:\n", name)
			t.Logf("input: %#v", testCase.input)
			t.Logf("expected: %#v, %#v\n", testCase.expectedParsed, testCase.expectedToBeExpanded)
			t.Logf("actual: %#v, %#v\n", actualParsed, actualToBeExpanded)
			t.Fail()
		}
	}
}

func TestSadParseTemplate(t *testing.T) {
	testCases := map[string]struct {
		input                string
		expectedErrorMessage string
	}{
		"only opening brace": {
			input:                `{hi`,
			expectedErrorMessage: "invalid syntax: missing closing '}'",
		},
		"only closing brace": {
			input:                `hi}`,
			expectedErrorMessage: "invalid syntax: encountered '}' without opening '{'",
		},
		"only opening brace, closing escaped": {
			input:                `{\}`,
			expectedErrorMessage: "invalid syntax: missing closing '}'",
		},
		"only closing brace, opening escaped": {
			input:                `\{}`,
			expectedErrorMessage: "invalid syntax: encountered '}' without opening '{'",
		},
		"braces within braces": {
			input:                "{{}}",
			expectedErrorMessage: "invalid syntax: second '{' without closing '}'",
		},
		"single brace within braces": {
			input:                "{{}",
			expectedErrorMessage: "invalid syntax: second '{' without closing '}'",
		},
		"double closing/missing opening": {
			input:                "{}}",
			expectedErrorMessage: "invalid syntax: encountered '}' without opening '{'",
		},
	}

	for name, testCase := range testCases {
		_, _, err := parseTemplate(testCase.input)
		// current comparing the error message only
		if err.Error() != testCase.expectedErrorMessage {
			t.Logf("test %s: should get error\n", name)
			t.Logf("expected: %s\n", testCase.expectedErrorMessage)
			t.Logf("got: %s\n", err.Error())
			t.Fail()
		}
	}
}
