package kego

import (
	"fmt"
	"os"
	"sync"
)

// concurrent map where
// 	key -> (fileId, recordSize, recordOffset, timestamp)

// Dir represents the position of a Record in the LogFile.
type Dir struct {
	fileId       string // let's use the filename for now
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

func (keydir *Keydir) Read(key []byte) (Dir, bool) {
	keydir.lock.RLock()
	defer keydir.lock.RUnlock()
	dir, ok := keydir.data[string(key)]
	fmt.Fprintf(os.Stdout, "\tdir: %+v\n", dir)
	return dir, ok
}

func (keydir *Keydir) Write(key []byte, dir Dir) {
	keydir.lock.Lock()
	defer keydir.lock.Unlock()
	keydir.data[string(key)] = dir
}
