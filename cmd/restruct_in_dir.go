package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/heckerman2077/renamer/restruct"
)

type renameEntry struct {
	originalPath   string
	renamedPath    string
	isDir          bool
	recursionDepth int
	err            error
}

type errObtainingMetadata struct {
	originalPath string
}

func (e errObtainingMetadata) Error() string {
	return fmt.Sprintf("error obtaining metadata for '%s'", e.originalPath)
}

type errRenameAlreadyExists struct {
	originalPath     string
	alreadyExistPath string
	isDir            bool
}

func (e errRenameAlreadyExists) Error() string {
	return fmt.Sprintf("skipping '%s' -> '%s', '%s' already exists", e.originalPath, e.alreadyExistPath, e.alreadyExistPath)
}

type errMetadataNotEnabled struct {
	templateExpandStr string
}

func (e errMetadataNotEnabled) Error() string {
	return fmt.Sprintf("--metadata flag not provided, cannot find expand value for {%s}", e.templateExpandStr)
}

var errSkip = errors.New("skip")

func restructInDir(readDirFsys fs.ReadDirFS, path string, recursionDepth int, state restructCmdState) (renameEntries []renameEntry, e error) {
	files, err := readDirFsys.ReadDir(path)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if file.IsDir() && state.flags.recursive {
			if state.flags.recursive {
				dirPath := filepath.Join(path, file.Name())
				newState := restructCmdState{
					state.flags,
					state.r,
				}
				entries, err := restructInDir(readDirFsys, dirPath, recursionDepth+1, newState)
				if err != nil {
					return nil, err
				}
				renameEntries = append(renameEntries, entries...)
			}
			if !state.flags.includeDirectories {
				continue
			}
		}
		entry, err := restructRename(file, path, recursionDepth, state)
		if err != nil {
			if ok := errors.Is(err, errSkip); ok {
				continue
			}
			return nil, err
		}
		renameEntries = append(renameEntries, entry)
	}
	return renameEntries, nil
}

// if a errSkip error is returned, it means that this entry should be skipped
// any other non-nil error indicates a fatal error
func restructRename(file fs.DirEntry, path string, recursionDepth int, state restructCmdState) (renameEntry, error) {
	if file.IsDir() {
		// if --include-directories flag is not provided, skip to the next DirEntry, do not rename a directory
		if !state.flags.includeDirectories {
			return renameEntry{}, errSkip
		}
	}

	originalName := file.Name()
	originalPath := filepath.Join(path, originalName)

	var metadata map[string]string
	if state.flags.metadataEnabled {
		var err error
		metadata, err = getMetadata(originalPath)
		if err != nil {
			return renameEntry{}, errObtainingMetadata{originalPath}
		}
	}

	newName, err := state.r.RestructString(originalName, metadata)
	if _, ok := errors.AsType[restruct.ErrREMatching](err); ok {
		// skip filesnames that do not fully match the regular expression
		return renameEntry{}, errSkip
	}
	if e, ok := errors.AsType[restruct.ErrExpandValueMapIsNil](err); ok {
		// maps is nil aka metadata not enabled
		return renameEntry{}, errMetadataNotEnabled{e.ExpandStr}
	}
	if e, ok := errors.AsType[restruct.ErrExpandValueNotFound](err); ok {
		return renameEntry{originalPath, "", file.IsDir(), recursionDepth, fmt.Errorf("skipping '%s', %w", originalPath, e)}, nil
	}
	if err != nil {
		// fatal error
		return renameEntry{}, err
	}
	renamedPath := filepath.Join(path, newName)

	// check if a file with newName already exists
	exists, isDir, err := fileExistsIsDir(renamedPath)
	if err != nil {
		// fatal error
		return renameEntry{}, err
	}
	if exists {
		return renameEntry{
				originalPath,
				renamedPath,
				file.IsDir(),
				recursionDepth,
				errRenameAlreadyExists{originalPath, renamedPath, isDir},
			},
			nil
	}

	return renameEntry{originalPath, renamedPath, file.IsDir(), recursionDepth, nil}, nil
}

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
