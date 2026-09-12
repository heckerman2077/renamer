package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/heckerman2077/renamer/restruct"
)

type restructCmdState struct {
	flags restructFlags
	r     restruct.Restruct
}

func handlerRestruct(flags restructFlags, path, reString, template string) error {
	// create and initialize restruct type

	r, err := restruct.CreateRestruct(reString, template)
	if err != nil {
		return err
	}

	if !flags.confirm {
		fmt.Println()
		fmt.Println("--------------- Renamer Preview ---------------")
		fmt.Println("-------------- Command: restruct --------------")
		fmt.Printf("regular expression: '%s'\n", r.GetRE())
		fmt.Printf("template: '%s'\n", r.GetTemplate())
		fmt.Println()
	}

	fsys := os.DirFS(path)
	readDirFsys, ok := fsys.(fs.ReadDirFS)
	if !ok {
		return errors.New("os.DirFS did not return a result implementing fs.ReadDirFS")
	}
	state := restructCmdState{
		flags,
		r,
	}
	renameEntries, skipped, err := restructInDir(readDirFsys, path, state)
	if err != nil {
		return err
	}

	if flags.confirm {
		renameCount := renameSyscall(renameEntries, state)
		fmt.Printf("Files renamed: %d\n", renameCount)
	} else {
		slices.SortFunc(renameEntries, func(a, b renameEntry) int {
			// sort by recursionDepth, smaller first
			// then by originalPath
			if a.recursionDepth == b.recursionDepth {
				return strings.Compare(a.originalPath, b.originalPath)
			}
			return a.recursionDepth - b.recursionDepth
		})
		renamePreviewCount(renameEntries, skipped)
		fmt.Println()
		fmt.Printf("Files to be renamed: %d\n", len(renameEntries))
		fmt.Println("--------------- End of Preview ---------------")
		fmt.Println("Run renamer again with the --confirm flag to apply the rename")
	}

	return nil
}
