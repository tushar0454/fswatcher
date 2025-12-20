package watcher

import (
	"syscall"
)

// Constants for inotify syscalls & flags
const (
	// Init flags
	IN_CLOEXEC  = 0x80000
	IN_NONBLOCK = 0x800

	// Event flags
	IN_CREATE     = 0x00000100
	IN_MODIFY     = 0x00000002
	IN_DELETE     = 0x00000200
	IN_MOVED_FROM = 0x00000040
	IN_MOVED_TO   = 0x00000080
	IN_ISDIR      = 0x40000000
)

// syscall wrappers
func inotifyInit(flags int) (fd int, err error) {
	return syscall.InotifyInit1(flags)
}

func inotifyWatch(fd int, pathname string, mask uint32) (wd int, err error) {
	return syscall.InotifyAddWatch(fd, pathname, mask)
}

func inotifyRmWatch(fd int, wd uint32) (err error) {
	_, err = syscall.InotifyRmWatch(fd, wd)
	return err
}

func read(fd int, buf []byte) (n int, err error) {
	return syscall.Read(fd, buf)
}

func close(fd int) (err error) {
	return syscall.Close(fd)
}
