package store

import (
	"os"
	"runtime"
)

// syncFile flushes a single file descriptor so the bytes survive a crash.
// Windows flushes on close and offers no read-handle fsync, so it is a no-op
// there and the atomic rename still guarantees a consistent document.
func syncFile(f *os.File) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	return f.Sync()
}

// syncPath opens path and flushes it before returning.
func syncPath(path string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

// syncDir flushes the directory entry for an atomic rename. Windows has no
// directory fsync equivalent, so it is a no-op there.
func syncDir(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
