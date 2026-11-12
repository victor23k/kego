package kego

import (
	"fmt"
	"os"
)

type Kego struct {
	dataFile *LogFile
	indexMem *Keydir
}

func (k *Kego) Close() error {
	return k.dataFile.Close()
}

func NewKego(dirName string) *Kego {
	err := os.Mkdir(dirName, 0750)
	if err != nil && !os.IsExist(err) {
		fmt.Fprint(os.Stderr, "Could not create storage log dir.")
		os.Exit(1)
	}

	var keydir *Keydir

	logReader, err := NewLogFileReader(dirName)
	if err == nil {
		keydir, err = RecoverKeydir(logReader)
		if err != nil {
			keydir = NewKeydir()
		}
	} else {
		keydir = NewKeydir()
	}

	logFile, err := NewWriteFile(dirName)
	if err != nil {
		fmt.Fprint(os.Stderr, "Could not create storage log file.")
		os.Exit(1)
	}

	return &Kego{
		dataFile: logFile,
		indexMem: keydir,
	}
}

func (kv *Kego) Get(key []byte) ([]byte, error) {
	dir, ok := kv.indexMem.Get(key)
	if !ok {
		return nil, nil
	}

	record, err := kv.dataFile.Fetch(dir)
	if err != nil {
		return nil, fmt.Errorf("error retrieving key: %w", err)
	}

	return record.val, nil
}

func (kv *Kego) Set(key []byte, val []byte) error {
	record := NewRecord(key, val)
	dir, err := kv.dataFile.Append(*record)
	if err != nil {
		return fmt.Errorf("error retrieving key: %w", err)
	}

	kv.indexMem.Set(key, *dir)

	return nil
}
