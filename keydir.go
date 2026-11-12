package kego

import (
	"io"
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

func (keydir *Keydir) Get(key []byte) (Dir, bool) {
	keydir.lock.RLock()
	defer keydir.lock.RUnlock()
	dir, ok := keydir.data[string(key)]
	return dir, ok
}

func (keydir *Keydir) Set(key []byte, dir Dir) {
	keydir.lock.Lock()
	defer keydir.lock.Unlock()
	keydir.data[string(key)] = dir
}

func RecoverKeydir(r *LogFileReader) (*Keydir, error) {
	keydir := NewKeydir()

	for {
		dir := &Dir{}
		_, key, err := r.Read(dir)
		defer r.Close()
		if err == io.EOF {
			return keydir, nil
		}
		if err != nil {
			return nil, err
		}

		keydir.Set(key, *dir)
	}
}
