package restruct

import (
	"slices"
	"testing"
)

func TestHappyParseTemplate(t *testing.T) {
	testCases := map[string]struct {
		input                  string
		expectedParsedTemplate []parsedTemplateElem
	}{
		"basic": {
			input: "first{2}third{4}fifth{end}",
			expectedParsedTemplate: []parsedTemplateElem{
				{"first", -2},
				{"", 2},
				{"third", -2},
				{"", 4},
				{"fifth", -2},
				{"end", -1},
			},
		},
		"empty": {
			input:                  "",
			expectedParsedTemplate: nil,
		},
		"only expanded part": {
			input: "{1}{2}{3}",
			expectedParsedTemplate: []parsedTemplateElem{
				{"", 1},
				{"", 2},
				{"", 3},
			},
		},
		"only fixed part": {
			// probably wouldn't want this as real input for renamer but anyway
			input: "something",
			expectedParsedTemplate: []parsedTemplateElem{
				{"something", -2},
			},
		},
		"non-escaped, empty braces should be ignored": {
			input: "hi{}{end}",
			expectedParsedTemplate: []parsedTemplateElem{
				{"hi", -2},
				{"end", -1},
			},
		},
		"escaping backslashes": {
			input: `\\{\\}`,
			expectedParsedTemplate: []parsedTemplateElem{
				{`\`, -2},
				{`\`, -1},
			},
		},
		"escaping braces": {
			input: `\{this is escaped\}{\{this is also escaped but within braces\}}`,
			expectedParsedTemplate: []parsedTemplateElem{
				{"{this is escaped}", -2},
				{"{this is also escaped but within braces}", -1},
			},
		},
		"any character after a single backslash should be treated literally": {
			// even for non-special characters, aka other than braces and the backslash itself
			// this means you can put single backslahes before regular characters and the backslash will be ignored
			input: `\f\ir\st{\2}th\ird{4}f\i\fth{e\nd}`,
			expectedParsedTemplate: []parsedTemplateElem{
				{"first", -2},
				{"", 2},
				{"third", -2},
				{"", 4},
				{"fifth", -2},
				{"end", -1},
			},
		},
	}

	for name, testCase := range testCases {
		actualParsedTemplate, err := parseTemplate(testCase.input)
		if err != nil {
			t.Errorf("test %v: should not get error: %v", name, err)
		}
		if !slices.Equal(testCase.expectedParsedTemplate, actualParsedTemplate) {
			t.Logf("test %v:\n", name)
			t.Logf("input: %v", testCase.input)
			t.Logf("expected: %v\n", testCase.expectedParsedTemplate)
			t.Logf("actual: %v\n", actualParsedTemplate)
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
		"negative capture group index": {
			input:                "{-1}",
			expectedErrorMessage: "invalid syntax: negative capture group reference {-1}",
		},
	}

	for name, testCase := range testCases {
		_, err := parseTemplate(testCase.input)
		// current comparing the error message only
		if err.Error() != testCase.expectedErrorMessage {
			t.Logf("test %s: should get error\n", name)
			t.Logf("expected: %s\n", testCase.expectedErrorMessage)
			t.Logf("got: %s\n", err.Error())
			t.Fail()
		}
	}
}
