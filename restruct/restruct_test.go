package restruct

import "testing"

func TestRestructHappy(t *testing.T) {
	testCases := map[string]struct {
		reString     string
		template     string
		input        string
		expandValues map[string]string
		// restructured returned string
		expectedOutput string
	}{
		"basic": {
			reString:       `(.*)(\d\d).*`,
			template:       "{1}_{2}.md",
			input:          "notes01.txt",
			expandValues:   nil,
			expectedOutput: "notes_01.md",
		},
		"only expanded parts": {
			reString:       `(.*)(\d\d)(.*)`,
			template:       "{2}{1}{3}",
			input:          "notes01.txt",
			expandValues:   nil,
			expectedOutput: "01notes.txt",
		},
		"basic usage with values in expandValues": {
			reString:       `(.*)(\d\d).*`,
			template:       "{1}_{2}_{date_modified}.md",
			input:          "notes01.txt",
			expandValues:   map[string]string{"date_modified": "19-07-2026"},
			expectedOutput: "notes_01_19-07-2026.md",
		},
		"capture group indices can have leading zeros": {
			reString:       `(.*)(\d\d).*`,
			template:       "{01}_{002}.md",
			input:          "notes01.txt",
			expandValues:   nil,
			expectedOutput: "notes_01.md",
		},
		"capture group index 0 is valid, references entire match": {
			reString:       `(.*)(\d\d).*`,
			template:       "prepend_something_{0}",
			input:          "notes01.txt",
			expandValues:   nil,
			expectedOutput: "prepend_something_notes01.txt",
		},
		"offset option": {
			reString:       `(.*)(\d\d).*`,
			template:       "{1}_{2:offset=1}.md",
			input:          "notes01.txt",
			expandValues:   nil,
			expectedOutput: "notes_2.md",
		},
		"padding option": {
			reString:       `(.*)(\d\d).*`,
			template:       "{1}_{2:pad=3}.md",
			input:          "notes01.txt",
			expandValues:   nil,
			expectedOutput: "notes_001.md",
		},
		"both offset and padding option": {
			reString:       `(.*)(\d\d).*`,
			template:       "{1}_{2:offset=11:pad=3}.md",
			input:          "notes01.txt",
			expandValues:   nil,
			expectedOutput: "notes_012.md",
		},
		"offset and padding option does nothing when the expand value is not numeric": {
			reString:       `(.*)(\..*)`,
			template:       "{1:offset=11:pad=3}{2}",
			input:          "mynote.txt",
			expandValues:   nil,
			expectedOutput: "mynote.txt",
		},
	}

	for name, testCase := range testCases {
		r, err := CreateRestruct(testCase.reString, testCase.template)
		if err != nil {
			t.Logf("test %s: should not get error calling RestructInit()", name)
			t.Logf("expected: nil, got: %s", err.Error())
			t.Fail()
		}
		actualOutput, err := r.RestructString(testCase.input, testCase.expandValues)
		if err != nil {
			t.Logf("test %s: should not get error calling RestructString()", name)
			t.Logf("expected: nil, got: %s", err.Error())
			t.Fail()
		}

		if testCase.expectedOutput != actualOutput {
			t.Logf("test %s:", name)
			t.Logf("expected: %s, got: %s", testCase.expectedOutput, actualOutput)
			t.Fail()
		}
	}
}

func TestRestructSad(t *testing.T) {
	testCases := map[string]struct {
		reString             string
		template             string
		input                string
		expandValues         map[string]string
		expectedErrorMessage string
	}{
		"map is nil but attempts to get value": {
			reString:             `(.*)(\d\d).*`,
			template:             "{1}_{2}_{map is nil}.md",
			input:                "notes01.txt",
			expandValues:         nil,
			expectedErrorMessage: "{map is nil} expand value not found",
		},
		"map is non-nil but attempts to get value from non-existant key": {
			reString:             `(.*)(\d\d).*`,
			template:             "{1}_{2}_{non-existant key}.md",
			input:                "notes01.txt",
			expandValues:         map[string]string{},
			expectedErrorMessage: "{non-existant key} expand value not found",
		},
		"capture group index out of bounds": {
			reString:             `(.*)(\d\d).*`,
			template:             "{1}_{2}_{3}.md",
			input:                "notes01.txt",
			expandValues:         nil,
			expectedErrorMessage: "this capture group is invalid: {3}, valid bounds: minimum = 0, maximum = 2",
		},
		"re and input do not match": {
			reString:             `a.*`,
			template:             "{1}_{2}.md",
			input:                "notes01.txt",
			expandValues:         nil,
			expectedErrorMessage: "the regular expression a.* does not fully match input string: notes01.txt",
		},
		"re and input match partially": {
			reString:             `(.*)(\d\d)`,
			template:             "{1}_{2}.md",
			input:                "notes01.txt",
			expandValues:         nil,
			expectedErrorMessage: `the regular expression (.*)(\d\d) does not fully match input string: notes01.txt`,
		},
	}

	for name, testCase := range testCases {
		r, err := CreateRestruct(testCase.reString, testCase.template)
		if err != nil {
			t.Logf("test %s: should not get error calling RestructInit()", name)
			t.Logf("expected: nil, got: %s", err.Error())
			t.Fail()
		}
		_, err = r.RestructString(testCase.input, testCase.expandValues)
		if err == nil || err.Error() != testCase.expectedErrorMessage {
			t.Logf("test %s: should get error\n", name)
			t.Logf("expected: %s\n", testCase.expectedErrorMessage)
			t.Logf("got: %v\n", err)
			t.Fail()
		}
	}
}
