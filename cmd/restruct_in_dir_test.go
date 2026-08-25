package cmd

import (
	"io"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/heckerman2077/renamer/restruct"
)

func TestRestructInDirHappy(t *testing.T) {
	testCases := map[string]struct {
		path                string
		reString            string
		template            string
		inputFsys           fs.ReadDirFS
		flags               restructFlags
		expectedOutput      string
		expectedRenameCount int
	}{
		"basic": {
			path:     ".",
			reString: `(note)(\d\d\.txt)`,
			template: "my_{1}s_{2}",
			inputFsys: fstest.MapFS{
				"note01.txt": &fstest.MapFile{},
				"note02.txt": &fstest.MapFile{},
				"note03.txt": &fstest.MapFile{},
			},
			flags: restructFlags{},
			expectedOutput: `    'note01.txt' -> 'my_notes_01.txt'
    'note02.txt' -> 'my_notes_02.txt'
    'note03.txt' -> 'my_notes_03.txt'
`,
			expectedRenameCount: 3,
		},
	}

	for name, testCase := range testCases {
		r, err := restruct.CreateRestruct(testCase.reString, testCase.template)
		if err != nil {
			t.Logf("test %s: should not get error calling CreateRestruct()", name)
			t.Logf("expected: nil, got: %s", err.Error())
			t.Fail()
		}

		// redirect os.Stdout
		stdout := os.Stdout
		rPipe, wPipe, err := os.Pipe()
		if err != nil {
			t.Error("os.Pipe() returned a non-nil error")
		}
		os.Stdout = wPipe

		actualRenameCount, err := RestructInDir(testCase.flags, testCase.inputFsys, testCase.path, r)

		os.Stdout = stdout
		if err := wPipe.Close(); err != nil {
			t.Error("Close() on pipe write end returned a non-nil error")
		}

		if err != nil {
			t.Logf("test %s: should not get error calling RestructInDir()", name)
			t.Logf("expected: nil, got: %s", err.Error())
			t.Fail()
		}
		rawOutput, err := io.ReadAll(rPipe)
		if err != nil {
			t.Error("io.ReadAll() returned a non-nil error")
		}
		actualOutput := string(rawOutput)

		if actualOutput != testCase.expectedOutput {
			t.Logf("test %s: output differs", name)
			t.Log("expected:")
			t.Log(testCase.expectedOutput)
			t.Log("got:")
			t.Log(actualOutput)
			t.Fail()
		}
		if actualRenameCount != testCase.expectedRenameCount {
			t.Logf("test %s: renameCount differs", name)
			t.Logf("expected: %d, got: %d", testCase.expectedRenameCount, actualRenameCount)
			t.Fail()
		}
	}
}
