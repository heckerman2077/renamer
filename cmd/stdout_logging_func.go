package cmd

import (
	"fmt"
	"os"
)

func renamePreviewCount(renameEntries []renameEntry, skipped []error) {
	if renameEntries == nil {
		return
	}
	for _, entry := range renameEntries {
		if entry.isDir {
			fmt.Print("d   ")
		} else {
			fmt.Print("    ")
		}
		fmt.Printf("'%s' -> '%s'\n", entry.originalPath, entry.renamedPath)
	}

	if skipped == nil {
		return
	}
	fmt.Println()
	fmt.Println("matches regular expresion but had to be skipped:")
	for _, skipReason := range skipped {
		fmt.Println(skipReason)
	}
}

func renameSyscall(renameEntries []renameEntry) (renameCount int) {
	for _, entry := range renameEntries {
		exists, existsAndIsDir, err := fileExistsIsDir(entry.renamedPath)
		if err != nil {
			// some kind of os level error
			fmt.Printf("skipping '%s' -> '%s', error: %v\n", entry.originalPath, entry.renamedPath, err)
			continue
		}
		if existsAndIsDir {
			// cannot overwrite
			fmt.Println(errRenameAlreadyExists{entry.originalPath, entry.renamedPath, existsAndIsDir})
			continue
		}
		if exists {
			// can overwrite
			// TODO overwrite flag, always skip for now
			overwriteFlag := false
			if !overwriteFlag {
				fmt.Println(errRenameAlreadyExists{entry.originalPath, entry.renamedPath, existsAndIsDir})
				continue
			}
		}

		// actual syscall
		if err := os.Rename(entry.originalPath, entry.renamedPath); err != nil {
			fmt.Printf("error renaming '%s' -> '%s': %v\n", entry.originalPath, entry.renamedPath, err)
		}
		renameCount++
	}
	return renameCount
}
