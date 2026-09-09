package cmd

import (
	"fmt"
	"os"
)

func renamePreviewCount(renameEntries []renameEntry) (renameCount int) {
	for _, entry := range renameEntries {
		if entry.err != nil {
			fmt.Println(entry.err)
		} else {
			renameCount++
			if entry.isDir {
				fmt.Print("d   ")
			} else {
				fmt.Print("    ")
			}
			fmt.Printf("'%s' -> '%s'\n", entry.originalPath, entry.renamedPath)
		}
	}
	return renameCount
}

func renameSyscall(renameEntries []renameEntry) (renameCount int) {
	for _, entry := range renameEntries {
		if entry.err != nil {
			continue
		}
		exists, isDir, err := fileExistsIsDir(entry.renamedPath)
		if err != nil {
			// some kind of os level error
			fmt.Printf("skipping '%s' -> '%s', error: %v\n", entry.originalPath, entry.renamedPath, err)
			continue
		}
		if exists {
			if isDir {
				// cannot overwrite
				fmt.Printf("skipping '%s' -> '%s', '%s' already exists and is a directory\n", entry.originalPath, entry.renamedPath, entry.renamedPath)
				continue
			} else {
				// can overwrite
				// TODO overwrite flag, always skip for now
				overwriteFlag := false
				if !overwriteFlag {
					fmt.Printf("skipping '%s' -> '%s', '%s' already exists\n", entry.originalPath, entry.renamedPath, entry.renamedPath)
					continue
				}
			}
		}
		if err := os.Rename(entry.originalPath, entry.renamedPath); err != nil {
			fmt.Printf("error renaming '%s' -> '%s': %v\n", entry.originalPath, entry.renamedPath, err)
		}
		renameCount++
	}
	return renameCount
}
