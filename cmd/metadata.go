package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func getMetadata(path string) (map[string]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	metadata := map[string]string{}

	// metatdata provided by os.Stat (basically every file has these)
	metadata["size"] = fmt.Sprintf("%dB", info.Size())
	metadata["mod_time"] = info.ModTime().Format(time.TimeOnly)
	metadata["mod_date"] = info.ModTime().Format(time.DateOnly)

	// parse metadata for specific file types

	_, extension, ok := strings.CutLast(path, ".")
	if !ok {
		return metadata, nil
	}
	extension = strings.ToLower(extension)

	switch extension {
	case "jpg", "jpeg", "tif", "tiff", "wav", "png", "webp":
		imgMetadata(path, metadata)
	}

	return metadata, nil
}
