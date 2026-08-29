package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/heckerman2077/renamer/restruct"
)

func RestructInDir(flags restructFlags, readDirFsys fs.ReadDirFS, path string, r restruct.Restruct) (renameCount int, e error) {
	// to store the paths of subdirectories found
	// recurse into them right before returning if --recursive flag is given
	var subdirPaths []string

	files, err := readDirFsys.ReadDir(path)
	if err != nil {
		return renameCount, err
	}

	for _, file := range files {
		if file.IsDir() {
			if flags.recursive {
				// storing the paths of directories but not recursing right here
				// a QoL thing so you don't get a subdirectory rename in the middle of regular files
				// to avoid stuff like this:
				// file01.txt -> file01.md
				// subdir/otherfile.txt -> subdir/otherfile.md
				// file02.txt -> file02.md
				subdirPaths = append(subdirPaths, filepath.Join(path, file.Name()))
			}

			// if --include-directories flag is not provided, skip to the next DirEntry, do not rename a directory
			if !flags.includeDirectories {
				continue
			}
		}

		oldName := file.Name()
		oldPath := filepath.Join(path, oldName)

		var metadata map[string]string
		if flags.metadataEnabled {
			metadata, err = getMetadata(oldPath)
			if err != nil {
				return renameCount, fmt.Errorf("error obtaining metadata for '%s': %w", oldPath, err)
			}
		}

		newName, err := r.RestructString(oldName, metadata)
		if _, ok := errors.AsType[restruct.ErrREMatching](err); ok {
			// skip filesnames that do not fully match the regular expression
			continue
		}
		if e, ok := errors.AsType[restruct.ErrExpandValueMapIsNil](err); ok {
			// maps is nil aka metadata not enabled
			return renameCount, fmt.Errorf("--metadata flag not provided, cannot find expand value for {%s}", e.ExpandStr)
		}
		if e, ok := errors.AsType[restruct.ErrExpandValueNotFound](err); ok {
			fmt.Printf("skipping '%s' expand value for {%s} not found\n", oldName, e.ExpandStr)
			continue
		}
		if err != nil {
			// fatal error
			return renameCount, err
		}
		newPath := filepath.Join(path, newName)

		// check if a file with newName already exists
		exists, isDir, err := fileExistsIsDir(newPath)
		if err != nil {
			// fatal error
			return renameCount, err
		}
		if exists {
			fmt.Printf("attempting rename: '%s' -> '%s'\n", oldPath, newPath)
			if isDir {
				// is directory, not overwritable
				fmt.Printf("but '%s' already exists and is a directory\n", newPath)
				fmt.Println("skipping...")
				continue
			}

			// is regular file, overwritable
			fmt.Printf("but '%s' already exists\n", newPath)
			// TODO prompt for overwrite

			fmt.Println("skipping...")
			continue
		}

		// to be renamed or actually renamed depending on the presence --confirm
		renameCount++

		// only print preview if confirm flag not present
		if !flags.confirm {
			// indicate if the entry is a directory
			if file.IsDir() {
				fmt.Print("d   ")
			} else {
				fmt.Print("    ")
			}

			fmt.Printf("'%s' -> '%s'\n", oldPath, newPath)
			continue
		}

		// actual rename operation
		if err := os.Rename(oldPath, newPath); err != nil {
			return renameCount, err
		}
	}

	if flags.recursive {
		// recurse into subdirectories and add its renameCount
		for _, subdirPath := range subdirPaths {
			subdirRenameCount, err := RestructInDir(flags, readDirFsys, subdirPath, r)
			renameCount += subdirRenameCount
			if err != nil {
				return renameCount, err
			}
		}
	}

	return renameCount, nil
}
