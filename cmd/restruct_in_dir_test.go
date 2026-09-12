package cmd

import (
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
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
		"recursive": {
			path:     ".",
			reString: `(note)(\d\d\.txt)`,
			template: "my_{1}s_{2}",
			inputFsys: fstest.MapFS{
				"note01.txt":        &fstest.MapFile{},
				"note02.txt":        &fstest.MapFile{},
				"note03.txt":        &fstest.MapFile{},
				"subdir/note04.txt": &fstest.MapFile{},
				"subdir/note05.txt": &fstest.MapFile{},
			},
			flags: restructFlags{recursive: true},
			expectedOutput: `    'note01.txt' -> 'my_notes_01.txt'
    'note02.txt' -> 'my_notes_02.txt'
    'note03.txt' -> 'my_notes_03.txt'
    'subdir/note04.txt' -> 'subdir/my_notes_04.txt'
    'subdir/note05.txt' -> 'subdir/my_notes_05.txt'
`,
			expectedRenameCount: 5,
		},
		"deeper recursive": {
			path:     ".",
			reString: `(note)(\d\d\.txt)`,
			template: "my_{1}s_{2}",
			inputFsys: fstest.MapFS{
				"note01.txt":                       &fstest.MapFile{},
				"note02.txt":                       &fstest.MapFile{},
				"note03.txt":                       &fstest.MapFile{},
				"subdir/note04.txt":                &fstest.MapFile{},
				"subdir/note05.txt":                &fstest.MapFile{},
				"subdir/deeper/note06.txt":         &fstest.MapFile{},
				"subdir/deeper/deepest/note07.txt": &fstest.MapFile{},
			},
			flags: restructFlags{
				recursive: true,
			},
			expectedOutput: `    'note01.txt' -> 'my_notes_01.txt'
    'note02.txt' -> 'my_notes_02.txt'
    'note03.txt' -> 'my_notes_03.txt'
    'subdir/note04.txt' -> 'subdir/my_notes_04.txt'
    'subdir/note05.txt' -> 'subdir/my_notes_05.txt'
    'subdir/deeper/note06.txt' -> 'subdir/deeper/my_notes_06.txt'
    'subdir/deeper/deepest/note07.txt' -> 'subdir/deeper/deepest/my_notes_07.txt'
`,
			expectedRenameCount: 7,
		},
		"should not recurse without flag": {
			path:     ".",
			reString: `(note)(\d\d\.txt)`,
			template: "my_{1}s_{2}",
			inputFsys: fstest.MapFS{
				"note01.txt":        &fstest.MapFile{},
				"note02.txt":        &fstest.MapFile{},
				"note03.txt":        &fstest.MapFile{},
				"subdir/note04.txt": &fstest.MapFile{},
				"subdir/note05.txt": &fstest.MapFile{},
			},
			flags: restructFlags{},
			expectedOutput: `    'note01.txt' -> 'my_notes_01.txt'
    'note02.txt' -> 'my_notes_02.txt'
    'note03.txt' -> 'my_notes_03.txt'
`,
			expectedRenameCount: 3,
		},
		"rename directories with -d": {
			path:     ".",
			reString: `(note)(\d\d\.txt)`,
			template: "my_{1}s_{2}",
			inputFsys: fstest.MapFS{
				"note01.txt": &fstest.MapFile{},
				"note02.txt": &fstest.MapFile{},
				"note03.txt": &fstest.MapFile{},
				"note04.txt": &fstest.MapFile{Mode: fs.ModeDir},
			},
			flags: restructFlags{includeDirectories: true},
			expectedOutput: `    'note01.txt' -> 'my_notes_01.txt'
    'note02.txt' -> 'my_notes_02.txt'
    'note03.txt' -> 'my_notes_03.txt'
d   'note04.txt' -> 'my_notes_04.txt'
`,
			expectedRenameCount: 4,
		},
		"skip directories without flag": {
			path:     ".",
			reString: `(note)(\d\d\.txt)`,
			template: "my_{1}s_{2}",
			inputFsys: fstest.MapFS{
				"note01.txt": &fstest.MapFile{},
				"note02.txt": &fstest.MapFile{},
				"note03.txt": &fstest.MapFile{},
				"note04.txt": &fstest.MapFile{Mode: fs.ModeDir},
			},
			flags: restructFlags{},
			expectedOutput: `    'note01.txt' -> 'my_notes_01.txt'
    'note02.txt' -> 'my_notes_02.txt'
    'note03.txt' -> 'my_notes_03.txt'
`,
			expectedRenameCount: 3,
		},
		"skip files that do not fully match the re": {
			path:     ".",
			reString: `(note)(\d\d\.txt)`,
			template: "my_{1}s_{2}",
			inputFsys: fstest.MapFS{
				"note01.txt":            &fstest.MapFile{},
				"note02.txt":            &fstest.MapFile{},
				"does_not_match_re.txt": &fstest.MapFile{},
			},
			flags: restructFlags{},
			expectedOutput: `    'note01.txt' -> 'my_notes_01.txt'
    'note02.txt' -> 'my_notes_02.txt'
`,
			expectedRenameCount: 2,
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

		state := restructCmdState{
			testCase.flags,
			r,
			testCase.inputFsys,
		}
		renameEntries, skipped, err := restructInDir(testCase.path, state)
		slices.SortFunc(renameEntries, func(a, b renameEntry) int {
			// sort by recursionDepth, smaller first
			// then by originalPath
			if a.recursionDepth == b.recursionDepth {
				return strings.Compare(a.originalPath, b.originalPath)
			}
			return a.recursionDepth - b.recursionDepth
		})
		renamePreviewCount(renameEntries, skipped)
		actualRenameCount := len(renameEntries)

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
			t.Logf("expected:\n%s", testCase.expectedOutput)
			t.Logf("got:\n%s", actualOutput)
			t.Fail()
		}
		if actualRenameCount != testCase.expectedRenameCount {
			t.Logf("test %s: renameCount differs", name)
			t.Logf("expected: %d, got: %d", testCase.expectedRenameCount, actualRenameCount)
			t.Fail()
		}
	}
}
