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

	index *Index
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
	logManager, err := NewLogFileManager(dirName, logReader, func() uint64 {
		return k.nextFileId.Add(1)
	})
	if err != nil {
		fmt.Fprint(os.Stderr, "could not create log manager.")
		os.Exit(1)
	}

	index, err := RecoverIndex(logReader)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	k.nextFileId.Store(activeFileId)
	k.logManager = logManager
	k.reader = logReader
	k.index = index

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
		return fmt.Errorf("error writing key: %w", err)
	}

	k.index.Set(key, *dir)

	return nil
}
