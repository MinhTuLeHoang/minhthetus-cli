//go:build windows

package sys

import "os"

type inodeKey struct {
	dev uint64
	ino uint64
}

func actualFileDiskUsage(info os.FileInfo) (bytes int64, key inodeKey, isHardlink bool) {
	if info == nil {
		return 0, inodeKey{}, false
	}
	return info.Size(), inodeKey{}, false
}
