//go:build !windows

package sys

import (
	"os"
	"syscall"
)

type inodeKey struct {
	dev uint64
	ino uint64
}

// actualFileDiskUsage returns the real allocated disk usage in bytes (st_blocks * 512)
// so sparse files (e.g. Docker/VM images) do not report multi-terabyte apparent sizes.
// If the file is hardlinked (nlink > 1), it also returns its inodeKey so callers can
// count each physical inode only once.
func actualFileDiskUsage(info os.FileInfo) (bytes int64, key inodeKey, isHardlink bool) {
	if info == nil {
		return 0, inodeKey{}, false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat == nil {
		return info.Size(), inodeKey{}, false
	}

	bytes = stat.Blocks * 512
	if bytes < 0 {
		bytes = 0
	}

	if uint64(stat.Nlink) > 1 {
		return bytes, inodeKey{
			dev: uint64(stat.Dev),
			ino: uint64(stat.Ino),
		}, true
	}
	return bytes, inodeKey{}, false
}
