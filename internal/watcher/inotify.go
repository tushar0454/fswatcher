package watcher

import (
	"unsafe"
)

type InotifyEvent struct {
	WD     int32
	Mask   uint32
	Cookie uint32
	Len    uint32
}

type InotifyWatcher struct {
	fd       int
	wdToPath map[int32]string

	Events chan Event
	Errors chan error
}

type Event struct {
}

func parseInotifyEvent(buf []byte, offset int) (*InotifyEvent, string, int) {
	evt := (*InotifyEvent)(unsafe.Pointer(&buf[offset]))

	nameOffset := offset + int(unsafe.Sizeof(InotifyEvent{}))
	name := ""

	if evt.Len > 0 {
		raw := buf[nameOffset : nameOffset+int(evt.Len)]
		name = string(raw[:len(raw)-1])
	}

	nextOffset := nameOffset + int(evt.Len)
	return evt, name, nextOffset
}

func NewInotifyWatcher() (*InotifyWatcher, error) {
	fd, err := inotifyInit(IN_CLOEXEC | IN_NONBLOCK)
	if err != nil {
		return nil, err
	}

	w := &InotifyWatcher{
		fd:       fd,
		wdToPath: make(map[int32]string),
		Events:   make(chan Event, 16),
		Errors:   make(chan error, 1),
	}

	return w, nil
}
