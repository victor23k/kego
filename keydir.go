package kego

import "sync"

// concurrent map where
// 	key -> (fileId, recordSize, recordOffset, timestamp)

// Dir represents the position of a Record in the LogFile.
type Dir struct {
	// fileId       uint32 // not sure what type it should be
	recordSize   uint32 // a record must be < 4GiB
	recordOffset int64
	timestamp    int64
}

type Keydir struct {
	lock sync.RWMutex
	data map[string]Dir
}

func NewKeydir() *Keydir {
	return &Keydir{
		data: map[string]Dir{},
	}
}

func (keydir *Keydir) Read(key string) (Dir, bool) {
	keydir.lock.RLock()
	defer keydir.lock.RUnlock()
	dir, ok := keydir.data[key]
	return dir, ok
}

func (keydir *Keydir) Write(key string, dir Dir) {
	keydir.lock.Lock()
	defer keydir.lock.Unlock()
	keydir.data[key] = dir
}
