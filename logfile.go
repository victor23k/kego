package kego

import (
	"fmt"
	"os"
	"time"
)

// LogFile represents the disk storage structure.
type LogFile struct {
	file   *os.File
	offset uint32
}

func NewLogFile() *LogFile {
	file, err := os.OpenFile("kego_log", os.O_RDWR|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		fmt.Fprint(os.Stderr, "Could not create storage log file.")
		os.Exit(1)
	}

	return &LogFile{
		file:   file,
		offset: 0,
	}
}

// Append writes key and the data record sequentially to the LogFile.
func (log *LogFile) Append(rec Record) (*Dir, error) {
	var err error
	defer func() {
		if err != nil {
			err = fmt.Errorf("appending to data file: %w", err)
		}
	}()

	_, err = log.file.Write(rec.key)
	if err != nil {
		return nil, err
	}

	binaryRec, err := rec.MarshalBinary()
	if err != nil {
		return nil, err
	}

	_, err = log.file.Write(binaryRec)
	if err != nil {
		return nil, err
	}

	offset, err := log.file.Seek(0, os.SEEK_CUR)
	if err != nil {
		return nil, err
	}

	return &Dir{
		recordSize:   uint32(len(binaryRec)),
		recordOffset: offset,
		timestamp:    time.Now().UnixMilli(),
	}, nil
}
