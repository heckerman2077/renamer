package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/heckerman2077/renamer/restruct"
)

func RestructInDir(readDirFsys fs.ReadDirFS, path string, r restruct.Restruct) (renameCount int, e error) {
	// to store the paths of subdirectories found
	// recurse into them right before returning if --recursive flag is given
	var subdirPaths []string

	files, err := readDirFsys.ReadDir(path)
	if err != nil {
		return renameCount, err
	}

	for _, file := range files {
		if file.IsDir() {
			if Recursive {
				// storing the paths of directories but not recursing right here
				// a QoL thing so you don't get a subdirectory rename in the middle of regular files
				// to avoid stuff like this:
				// file01.txt -> file01.md
				// subdir/otherfile.txt -> subdir/otherfile.md
				// file02.txt -> file02.md
				subdirPaths = append(subdirPaths, filepath.Join(path, file.Name()))
			}

			// if --include-directories flag is not provided, skip to the next DirEntry, do not rename a directory
			if !IncludeDirectories {
				continue
			}
		}

		oldName := file.Name()
		oldPath := filepath.Join(path, oldName)

		var metadata map[string]string
		if MetadataEnabled {
			metadata, err = getMetadata(oldPath)
			if err != nil {
				return renameCount, fmt.Errorf("error obtaining metadata for '%s': %w", oldPath, err)
			}
		}

		newName, err := r.RestructString(oldName, metadata)
		if _, ok := errors.AsType[restruct.REMatchingError](err); ok {
			// skip filesnames that do not fully match the regular expression
			continue
		}
		if e, ok := errors.AsType[restruct.ExpandValueNotFoundError](err); ok {
			if !MetadataEnabled {
				return renameCount, fmt.Errorf("%w, run renamer with --metadata flag to enable metadata", e)
			}

			fmt.Printf("Expand value for {%s} not found, skipping...\n", e.ExpandKey)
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
		if !Confirm {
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

	if Recursive {
		// recurse into subdirectories and add its renameCount
		for _, subdirPath := range subdirPaths {
			// getting a sub filesystem for subdirectory
			subFsys, err := fs.Sub(readDirFsys, subdirPath)
			if err != nil {
				return renameCount, err
			}
			// asserting the sub filesystem to be a fs.ReadDirFS type
			readDirSubFsys, ok := subFsys.(fs.ReadDirFS)
			if !ok {
				return renameCount, errors.New("call to fs.Sub on a fs.ReadDirFS type did not return the same type")
			}

			subdirRenameCount, err := RestructInDir(readDirSubFsys, subdirPath, r)
			renameCount += subdirRenameCount
			if err != nil {
				return renameCount, err
			}
		}
	}

	return renameCount, nil
}
