package cmd

import (
	"errors"
	"io/fs"
	"path/filepath"

	"github.com/heckerman2077/renamer/restruct"
)

func restructInDir(readDirFsys fs.ReadDirFS, path string, state restructCmdState) (renameEntries []renameEntry, runtimeSkipped []error, err error) {
	filesToRename, err := getFilesToRename(readDirFsys, path, 0, state)
	if err != nil {
		return nil, nil, err
	}

	return restructRename(filesToRename, state)
}

func getFilesToRename(readDirFsys fs.ReadDirFS, path string, recursionDepth int, state restructCmdState) (toBeRenamed []fileRenameArgs, err error) {
	files, err := readDirFsys.ReadDir(path)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if file.IsDir() {
			if state.flags.recursive {
				dirPath := filepath.Join(path, file.Name())
				results, err := getFilesToRename(readDirFsys, dirPath, recursionDepth+1, state)
				if err != nil {
					return nil, err
				}
				toBeRenamed = append(toBeRenamed, results...)
			}
			if !state.flags.includeDirectories {
				continue
			}
		}

		toBeRenamed = append(toBeRenamed, fileRenameArgs{
			file.Name(),
			path,
			file.IsDir(),
			recursionDepth,
		})
	}
	return toBeRenamed, nil
}

// if a errSkip error is returned, it means that this entry should be skipped
// any other non-nil error indicates a fatal error
type fileRenameArgs struct {
	filename       string
	path           string
	isDir          bool
	recursionDepth int
}

type renameEntry struct {
	originalPath   string
	renamedPath    string
	isDir          bool
	recursionDepth int
}

// the runtimeSkipped error slice describes why some files cannot be renamed
// the two possible errors right now are errMetadataNotFound and errRenameAlreadyExists
func restructRename(toBeRenamed []fileRenameArgs, state restructCmdState) (renameEntries []renameEntry, runtimeSkipped []error, err error) {
	for _, args := range toBeRenamed {
		originalName := args.filename
		originalPath := filepath.Join(args.path, originalName)

		var metadata map[string]string
		if state.flags.metadataEnabled {
			var err error
			metadata, err = getMetadata(originalPath)
			if err != nil {
				return nil, nil, errObtainingMetadata{originalPath}
			}
		}

		newName, err := state.r.RestructString(originalName, metadata)
		if _, ok := errors.AsType[restruct.ErrREMatching](err); ok {
			// skip filesnames that do not fully match the regular expression
			continue
		}
		if e, ok := errors.AsType[restruct.ErrExpandValueNotFound](err); ok {
			// non-fatal, should skip
			runtimeSkipped = append(runtimeSkipped, errMetadataNotFound{args.filename, e.ExpandStr})
		}
		if e, ok := errors.AsType[restruct.ErrExpandValueMapIsNil](err); ok {
			// maps is nil aka metadata not enabled, fatal
			return nil, nil, errMetadataNotEnabled{e.ExpandStr}
		}
		if err != nil {
			// other fatal error
			return nil, nil, err
		}

		renamedPath := filepath.Join(args.path, newName)

		// check if a file with the new name already exists
		exists, existsAndIsDir, err := fileExistsIsDir(renamedPath)
		if err != nil {
			return nil, nil, err
		}
		if existsAndIsDir {
			// cannot overwrite a directory with os.Rename
			runtimeSkipped = append(runtimeSkipped, errRenameAlreadyExists{originalPath, renamedPath, existsAndIsDir})
			continue
		}
		if exists {
			// overwrite possible but do not overwrite by default
			// TODO add flag for overwriting
			todoOverwriteFlag := false
			if !todoOverwriteFlag {
				runtimeSkipped = append(runtimeSkipped, errRenameAlreadyExists{originalPath, renamedPath, existsAndIsDir})
				continue
			}
		}

		renameEntries = append(renameEntries, renameEntry{
			originalPath,
			renamedPath,
			args.isDir,
			args.recursionDepth,
		})
	}

	return renameEntries, runtimeSkipped, nil
}
