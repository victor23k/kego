package kego

import "fmt"

type Kego struct {
	dataFile *LogFile
	indexMem *Keydir
}

func NewKego(dirName string) Kego {
	return Kego{
		dataFile: NewLogFile(dirName),
		indexMem: NewKeydir(),
	}
}

func (kv Kego) Get(key []byte) ([]byte, error) {
	dir, ok := kv.indexMem.Read(key)
	if !ok {
		return nil, nil
	}

	record, err := kv.dataFile.Read(dir)
	if err != nil {
		return nil, fmt.Errorf("error retrieving key: %w", err)
	}

	return record.val, nil
}

func (kv Kego) Set(key []byte, val []byte) error {
	record := NewRecord(key, val)
	dir, err := kv.dataFile.Append(*record)
	if err != nil {
		return fmt.Errorf("error retrieving key: %w", err)
	}

	kv.indexMem.Write(key, *dir)

	return nil
}
