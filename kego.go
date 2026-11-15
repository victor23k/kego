package kego

import (
	"fmt"
	"os"
	"sync/atomic"
)

type Kego struct {
	nextFileId atomic.Uint64

	logManager *LogFileManager

	reader *LogReader

	index *Keydir
}

func (k *Kego) Close() error {
	return k.logManager.Close()
}

func NewKego(dirName string) *Kego {
	err := os.Mkdir(dirName, 0750)
	if err != nil && !os.IsExist(err) {
		fmt.Fprint(os.Stderr, "Could not create storage log dir.")
		os.Exit(1)
	}

	k := &Kego{}

	logReader, err := NewLogReader(dirName)
	activeFileId := logReader.MaxFileId()

	keydir, err := RecoverKeydir(logReader)
	if err != nil {
		fmt.Fprint(os.Stderr, "could not recover.")
		os.Exit(1)
	}

	k.nextFileId.Store(activeFileId)
	k.reader = logReader
	k.logManager = NewLogFileManager(dirName, k.reader, func() uint64 {
		return k.nextFileId.Add(1)
	})
	k.index = keydir

	return k
}

func (k *Kego) Get(key []byte) ([]byte, error) {
	dir, ok := k.index.Get(key)
	if !ok {
		return nil, nil
	}

	record, err := k.reader.Fetch(&dir)
	if err != nil {
		return nil, fmt.Errorf("error retrieving key: %w", err)
	}

	return record.val, nil
}

func (k *Kego) Set(key []byte, val []byte) error {
	record := NewRecord(key, val)
	dir, err := k.logManager.Append(*record)
	if err != nil {
		return fmt.Errorf("error retrieving key: %w", err)
	}

	k.index.Set(key, *dir)

	return nil
}
