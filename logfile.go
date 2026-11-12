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
	"time"
)

const filename = "WRITEFILE"

// LogFile represents the disk storage structure.
type LogFile struct {
	offset int64
	file   *os.File
}

func (log *LogFile) Close() error {
	return log.file.Close()
}

func NewWriteFile(dirName string) (*LogFile, error) {
	return newLogFile(dirName, os.O_RDWR|os.O_APPEND|os.O_CREATE)
}

func newLogFile(dirName string, flag int) (*LogFile, error) {
	file, err := os.OpenFile(dirName+"/"+filename, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0o664)
	if err != nil {
		fmt.Errorf("Could not open storage log file. %v", err)
		return nil, err
	}

	return &LogFile{
		file:   file,
		offset: 0,
	}, nil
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

// Fetch gets the record from the LogFile at Dir.
func (log *LogFile) Fetch(dir Dir) (*Record, error) {
	var err error
	defer func() {
		if err != nil {
			err = fmt.Errorf("reading from data file: %w", err)
		}
	}()

	buf := make([]byte, dir.recordSize)
	_, err = log.file.ReadAt(buf, dir.recordOffset)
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

func (l *LogFile) Read(buf []byte) (int, error) {
	n, err := l.file.Read(buf)
	l.offset += int64(n)
	if err != nil {
		return n, err
	}
	return n, nil
}

func (l *LogFile) Seek(offset int64, whence int) (int64, error) {
	n, err := l.file.Seek(offset, whence)
	l.offset = n
	if err != nil {
		return n, err
	}
	return n, nil
}

type LogFileReader struct {
	currentOffset int64
	logFile       *LogFile
}

func NewLogFileReader(dirName string) (*LogFileReader, error) {
	logFile, err := newLogFile(dirName, os.O_RDONLY)
	if err != nil {
		return nil, err
	}

	return &LogFileReader{
		currentOffset: 0,
		logFile:       logFile,
	}, nil
}

// Read constructs the Dir at the current offset position, returning the key.
func (r *LogFileReader) Read(dir *Dir) (int, []byte, error) {
	buf := make([]byte, headerLen)

	n, err := r.logFile.Read(buf)
	if err != nil {
		return n, nil, err
	}

	recordSize := GetRecordSize(buf)
	keyLen := GetKeySize(buf)
	timestamp, err := GetTimestamp(buf)
	if err != nil {
		return 0, nil, err
	}

	keyBuf := make([]byte, int(keyLen))
	n, err = r.logFile.Read(keyBuf)
	if err != nil {
		return n, nil, err
	}

	offset := r.currentOffset
	r.currentOffset += int64(recordSize)

	// jump seek pos to the next record
	_, err = r.logFile.Seek(r.currentOffset, io.SeekStart)
	if err != nil {
		return n, keyBuf, err
	}

	dir.fileId = r.logFile.file.Name()
	dir.recordSize = recordSize
	dir.recordOffset = offset
	dir.timestamp = timestamp

	return n, keyBuf, nil
}

func (r *LogFileReader) Close() error {
	return r.logFile.Close()
}
