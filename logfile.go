package kego

// Questions:
// NOTE: i'm reading Petrov Database Internals to answer these.
// 1. use only one logfile or more?
//    there is only one active writing data file. Once it reaches a max size,
//    it becomes a read-only data file and is replaced by a new data file.
// 2. how to structure the logfile?
//    data records are appended sequentially, no cells or pages.

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"time"
)

// LogFile represents the disk storage structure.
type LogFile struct {
	offset    uint32
	file      *os.File
	timestamp int64
}

func NewLogFile(dirName string) *LogFile {
	timestamp := time.Now().UnixMilli()

	err := os.Mkdir(dirName, 0750)
	if err != nil && !os.IsExist(err) {
		fmt.Fprint(os.Stderr, "Could not create storage log dir.")
		os.Exit(1)
	}

	filename := dirName + "/" + strconv.FormatInt(timestamp, 10) + ".kego.data"

	file, err := os.OpenFile(filename, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0o664)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not create storage log file. %v", err)
		os.Exit(1)
	}

	return &LogFile{
		file:      file,
		offset:    0,
		timestamp: timestamp,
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

	binaryRec, err := rec.MarshalBinary()
	if err != nil {
		return nil, err
	}

	offset, err := log.file.Seek(0, os.SEEK_CUR)
	if err != nil {
		return nil, err
	}

	_, err = log.file.Write(binaryRec)
	if err != nil {
		return nil, err
	}

	return &Dir{
		fileId:       log.file.Name(),
		recordSize:   uint32(len(binaryRec)),
		recordOffset: offset,
		timestamp:    time.Now().UnixMilli(),
	}, nil
}

// Read fetches data from the LogFile at Dir.
func (log *LogFile) Read(dir Dir) (*Record, error) {
	var err error
	defer func() {
		if err != nil {
			err = fmt.Errorf("reading from data file: %w", err)
		}
	}()

	_, err = log.file.Seek(dir.recordOffset, io.SeekStart)
	if err != nil {
		return nil, err
	}

	buf := make([]byte, dir.recordSize)
	_, err = io.ReadFull(log.file, buf)
	if err != nil {
		return nil, err
	}

	dataRecord := &Record{}
	err = dataRecord.UnmarshalBinary(buf)
	if err != nil {
		return nil, err
	}

	return dataRecord, nil
}
