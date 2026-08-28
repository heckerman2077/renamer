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
				{value: "first", elemType: literal},
				{value: "", elemType: 2},
				{value: "third", elemType: literal},
				{value: "", elemType: 4},
				{value: "fifth", elemType: literal},
				{value: "end", elemType: expanded},
			},
		},
		"empty": {
			input:                  "",
			expectedParsedTemplate: nil,
		},
		"only expanded part": {
			input: "{1}{2}{3}",
			expectedParsedTemplate: []parsedTemplateElem{
				{value: "", elemType: 1},
				{value: "", elemType: 2},
				{value: "", elemType: 3},
			},
		},
		"only fixed part": {
			// probably wouldn't want this as real input for renamer but anyway
			input: "something",
			expectedParsedTemplate: []parsedTemplateElem{
				{value: "something", elemType: literal},
			},
		},
		"escaping backslashes": {
			input: `\\{\\}`,
			expectedParsedTemplate: []parsedTemplateElem{
				{value: `\`, elemType: literal},
				{value: `\`, elemType: expanded},
			},
		},
		"escaping braces": {
			input: `\{this is escaped\}{\{this is also escaped but within braces\}}`,
			expectedParsedTemplate: []parsedTemplateElem{
				{value: "{this is escaped}", elemType: literal},
				{value: "{this is also escaped but within braces}", elemType: expanded},
			},
		},
		"any character after a single backslash should be treated literally": {
			// even for non-special characters, aka other than braces and the backslash itself
			// this means you can put single backslahes before regular characters and the backslash will be ignored
			input: `\f\ir\st{\2}th\ird{4}f\i\fth{e\nd}`,
			expectedParsedTemplate: []parsedTemplateElem{
				{value: "first", elemType: literal},
				{value: "", elemType: 2},
				{value: "third", elemType: literal},
				{value: "", elemType: 4},
				{value: "fifth", elemType: literal},
				{value: "end", elemType: expanded},
			},
		},
		"offset option": {
			input: "{hi:offset=1}",
			expectedParsedTemplate: []parsedTemplateElem{
				{value: "hi", elemType: expanded, expandOpts: expandOptions{set: true, offset: 1}},
			},
		},
		"offset option subtract": {
			input: "{hi:offset=-1}",
			expectedParsedTemplate: []parsedTemplateElem{
				{value: "hi", elemType: expanded, expandOpts: expandOptions{set: true, offset: -1}},
			},
		},
		"padding option": {
			input: "{hi:pad=3}",
			expectedParsedTemplate: []parsedTemplateElem{
				{value: "hi", elemType: expanded, expandOpts: expandOptions{set: true, padToLength: 3}},
			},
		},
		"multiple options in one expand value": {
			input: "{hi:offset=2:pad=3}",
			expectedParsedTemplate: []parsedTemplateElem{
				{value: "hi", elemType: expanded, expandOpts: expandOptions{set: true, offset: 2, padToLength: 3}},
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
			input:                `{hi\}`,
			expectedErrorMessage: "invalid syntax: missing closing '}'",
		},
		"only closing brace, opening escaped": {
			input:                `\{hi}`,
			expectedErrorMessage: "invalid syntax: encountered '}' without opening '{'",
		},
		"braces within braces": {
			input:                "{{hi}}",
			expectedErrorMessage: "invalid syntax: second '{' without closing '}'",
		},
		"single brace within braces": {
			input:                "{{hi}",
			expectedErrorMessage: "invalid syntax: second '{' without closing '}'",
		},
		"double closing/missing opening": {
			input:                "{hi}}",
			expectedErrorMessage: "invalid syntax: encountered '}' without opening '{'",
		},
		"negative capture group index": {
			input:                "{-1}",
			expectedErrorMessage: "invalid syntax: negative capture group reference {-1}",
		},
		"empty braces": {
			input:                "{}",
			expectedErrorMessage: "invalid syntax: empty braces '{}'",
		},
		"unknown option": {
			input:                "{hi:unknown}",
			expectedErrorMessage: "{hi:unknown} unknown option: 'unknown'",
		},
		"offset option non-numeric": {
			input:                "{hi:offset=word}",
			expectedErrorMessage: "{hi:offset=word} error parsing expand option 'offset=word': cannot convert to integer",
		},
		"padding option non-numeric": {
			input:                "{hi:pad=word}",
			expectedErrorMessage: "{hi:pad=word} error parsing expand option 'pad=word': cannot convert to integer",
		},
		"padding option non-positive": {
			input:                "{hi:pad=0}",
			expectedErrorMessage: "{hi:pad=0} option 'pad=0': pad length must be positive",
		},
	}

	for name, testCase := range testCases {
		_, err := parseTemplate(testCase.input)
		// current comparing the error message only
		if err == nil || err.Error() != testCase.expectedErrorMessage {
			t.Logf("test %s: should get error\n", name)
			t.Logf("expected: %s\n", testCase.expectedErrorMessage)
			t.Logf("got: %v\n", err)
			t.Fail()
		}
	}
}
