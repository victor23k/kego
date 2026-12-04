package engine

import (
	"io"
	"sync"
)

// Index assumes that the first keydir in the slice always points to
// the writefile.
type Index struct {
	keydirs []*Keydir
	lock    sync.RWMutex
}

func (idx *Index) Get(key []byte) (Dir, bool) {
	idx.lock.RLock()
	defer idx.lock.RUnlock()
	for _, keydir := range idx.keydirs {
		dir, ok := keydir.Get(key)
		if !ok {
			continue
		}
		return dir, true
	}

	return Dir{}, false
}

func (idx *Index) Set(key []byte, dir Dir) {
	idx.lock.RLock()
	defer idx.lock.RUnlock()
	idx.keydirs[0].Set(key, dir)
}

// Release removes a keydir from the index.
// Be sure to execute this after the keydir has been superseeded by compaction.
func (idx *Index) Release(fileId uint64) error {
	idx.lock.Lock()
	defer idx.lock.Unlock()
	n := 0
	for _, k := range idx.keydirs {
		if k.fileId != fileId {
			idx.keydirs[n] = k
			n++
		}
	}
	idx.keydirs = idx.keydirs[:n]

	return nil
}

func (idx *Index) NewWriteKeydir(keydir *Keydir) {
	idx.keydirs = append([]*Keydir{keydir}, idx.keydirs...)
}

// Dir represents the position of a Record in the LogFile.
type Dir struct {
	fileId       uint64
	recordSize   uint32 // a record must be < 4GiB
	recordOffset int64
	timestamp    int64
}

type Keydir struct {
	lock   sync.RWMutex
	data   map[string]Dir
	fileId uint64 // used to retire keydirs
}

func NewKeydir(fileId uint64) *Keydir {
	return &Keydir{
		data:   map[string]Dir{},
		fileId: fileId,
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

func RecoverIndex(reader *LogReader) (*Index, error) {
	keydirs := make([]*Keydir, len(reader.files))
	n := 0
	for fileId, log := range reader.files {
		keydir := NewKeydir(fileId)
		err := log.Scan(func(key []byte, dir *Dir) {
			keydir.Set(key, *dir)
		})
		if err != io.EOF && err != nil {
			return nil, err
		}

		keydirs[n] = keydir
		n++
	}

	return &Index{keydirs: keydirs}, nil
}
