package cmd

import (
	"errors"
	"io/fs"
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
		return renameEntry{originalPath, "", file.IsDir(), recursionDepth, errMetadataNotFound{file.Name(), e.ExpandStr}}, nil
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
