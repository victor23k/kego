package engine

import (
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

const maxFileSizeInBytes = 1 * 1000 * 1000 * 1000 // 1GB
const maxOldFilesBeforeCompaction = 3

// LogFileManager assumes that all files in the directory are kego data files.
type LogFileManager struct {
	nextFileId func() uint64
	directory  string
	activeFile *LogFile

	r *LogReader
}

func NewLogFileManager(directory string, reader *LogReader, idGen func() uint64) (*LogFileManager, error) {
	var activeFile *LogFile
	var err error

	if len(reader.files) > 0 {
		fileId := reader.MaxFileId()
		file, err := openLogFile(fileId, os.O_RDWR|os.O_APPEND, directory)
		if err != nil {
			return nil, err
		}
		stat, err := file.Stat()
		if err != nil {
			return nil, err
		}
		writeOffset := stat.Size()
		activeFile = &LogFile{file, fileId, writeOffset}
		log.Printf("Opened active file with id (%v), name (%v) and offset (%v)\n", fileId, stat.Name(), activeFile.writeOffset)
	} else {
		activeFile, err = NewWriteFile(idGen(), directory)
		if err != nil {
			return nil, err
		}

		file, err := openLogFile(activeFile.fileId, os.O_RDONLY, directory)
		if err != nil {
			return nil, err
		}
		log.Printf("Created active file with id (%v) and offset (%v)\n", activeFile.fileId, activeFile.writeOffset)
		readFile := &LogFile{file: file, fileId: activeFile.fileId, writeOffset: 0}
		reader.files[activeFile.fileId] = readFile
	}

	return &LogFileManager{
		nextFileId: idGen,
		directory:  directory,
		r:          reader,
		activeFile: activeFile,
	}, nil
}

// LogFile represents the disk storage structure.
type LogFile struct {
	file        *os.File
	fileId      uint64
	writeOffset int64
}

func (logfile *LogFile) Close() error {
	return logfile.file.Close()
}

func (logManager *LogFileManager) Close() error {
	err := logManager.activeFile.Close()
	if err != nil {
		return err
	}

	return logManager.r.Close()
}

func NewWriteFile(fileId uint64, directory string) (*LogFile, error) {
	file, err := openLogFile(fileId, os.O_RDWR|os.O_APPEND|os.O_CREATE, directory)
	if err != nil {
		return nil, err
	}

	return &LogFile{
		file:        file,
		fileId:      fileId,
		writeOffset: 0,
	}, nil
}

func openLogFile(fileId uint64, flag int, dirname string) (*os.File, error) {
	filename := fmt.Sprintf("%v.data", fileId)
	file, err := os.OpenFile(dirname+"/"+filename, flag, 0o664)
	if err != nil {
		err = fmt.Errorf("Could not open storage logfile file. %v", err)
		return nil, err
	}

	return file, nil
}

// Append writes key and the data record sequentially to the LogFile.
func (m *LogFileManager) Append(rec Record) (*Dir, error) {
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

	recordSize := uint32(len(binaryRec))
	if int64(recordSize)+m.activeFile.writeOffset > maxFileSizeInBytes {
		m.RotateWriteFile()
	}

	return m.activeFile.Append(binaryRec)
}

func (m *LogFileManager) RotateWriteFile() error {
	// TODO: we should acquire a lock here
	oldFile := m.activeFile
	newActiveFile, err := NewWriteFile(m.nextFileId(), m.directory)
	if err != nil {
		return err
	}

	m.activeFile = newActiveFile
	// TODO: release lock here

	oldFile.Close()
	readFile, err := openLogFile(oldFile.fileId, os.O_RDONLY, m.directory)
	if err != nil {
		return err
	}
	oldFile = &LogFile{
		file:        readFile,
		fileId:      oldFile.fileId,
		writeOffset: 0,
	}

	m.r.files[oldFile.fileId] = oldFile
	if m.r.Len() > maxOldFilesBeforeCompaction {
		// queue compaction task
	}
	return nil
}

// Append writes key and the data record sequentially to the LogFile.
func (logfile *LogFile) Append(rec []byte) (*Dir, error) {
	var err error
	defer func() {
		if err != nil {
			err = fmt.Errorf("appending to data file: %w", err)
		}
	}()

	_, err = logfile.file.Write(rec)
	if err != nil {
		return nil, err
	}

	currentOffset := logfile.writeOffset
	logfile.writeOffset += int64(len(rec))

	return &Dir{
		fileId:       logfile.fileId,
		recordSize:   uint32(len(rec)),
		recordOffset: currentOffset,
		timestamp:    time.Now().UnixMilli(),
	}, nil
}

// Fetch gets the record from the LogFile at Dir.
func (logfile *LogFile) Fetch(dir *Dir) (_ *Record, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("reading from data file: %w", err)
		}
	}()

	buf := make([]byte, dir.recordSize)
	_, err = logfile.file.ReadAt(buf, dir.recordOffset)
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
	l.writeOffset += int64(n)
	if err != nil {
		return n, err
	}
	return n, nil
}

func (l *LogFile) Seek(offset int64, whence int) (int64, error) {
	n, err := l.file.Seek(offset, whence)
	l.writeOffset = n
	if err != nil {
		return n, err
	}
	return n, nil
}

type LogReader struct {
	files     map[uint64]*LogFile
	directory string
}

func NewLogReader(dirname string) (*LogReader, error) {
	// open all files in dir as read files
	files, err := os.ReadDir(dirname)
	if err != nil {
		return nil, err
	}
	logfiles := make(map[uint64]*LogFile, len(files))

	for _, f := range files {
		if f.IsDir() {
			continue
		}

		fileId, err := parseFileId(f.Name())
		if err != nil {
			log.Printf("error parsing file id: %v", err)
			continue
		}

		readFile, err := openLogFile(fileId, os.O_RDONLY, dirname)
		if err != nil {
			log.Printf("error opening file: %v", err)
			continue
		}

		logfiles[fileId] = &LogFile{
			file:        readFile,
			fileId:      fileId,
			writeOffset: 0,
		}
	}

	return &LogReader{
		files:     logfiles,
		directory: dirname,
	}, nil
}

func (r *LogReader) Len() int {
	return len(r.files)
}

func (r *LogReader) Close() error {
	for _, logfile := range r.files {
		err := logfile.Close()
		if err != nil {
			return err
		}
	}

	return nil
}

func (r LogReader) Fetch(dir *Dir) (*Record, error) {
	dataFile, ok := r.files[dir.fileId]
	if !ok {
		return nil, errors.New("no data file for dir")
	}

	return dataFile.Fetch(dir)
}

// Scan goes through all records in file and executes an updater function
// for each record.
func (logfile *LogFile) Scan(updater func([]byte, *Dir)) error {
	headerBuf := make([]byte, headerLen)
	offset := 0

	for {
		_, err := logfile.Read(headerBuf)
		if err != nil {
			return err // we will eventually reach EOF and return here
		}

		recordSize := GetRecordSize(headerBuf)
		keyLen := GetKeySize(headerBuf)
		timestamp, err := GetTimestamp(headerBuf)
		if err != nil {
			return err
		}

		keyBuf := make([]byte, int(keyLen))
		_, err = logfile.Read(keyBuf)
		if err != nil {
			return err
		}

		recordOffset := offset
		offset += int(recordSize)

		// jump seek pos to the next record
		_, err = logfile.Seek(int64(offset), io.SeekStart)
		if err != nil {
			return err
		}

		updater(keyBuf, &Dir{
			fileId:       logfile.fileId,
			recordSize:   recordSize,
			recordOffset: int64(recordOffset),
			timestamp:    timestamp,
		})
	}

	return nil
}

func (r *LogReader) MaxFileId() uint64 {
	if len(r.files) == 0 {
		return 0
	}

	fileIds := slices.Sorted(maps.Keys(r.files))
	return fileIds[len(fileIds)-1]
}

func parseFileId(filename string) (uint64, error) {
	parts := strings.Split(filename, ".")
	if len(parts) < 2 {
		return 0, errors.New(fmt.Sprintf("%v not a data file name.", filename))
	}

	fileId, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return 0, errors.New(fmt.Sprintf("%v not a data file name.", filename))

	}
	return fileId, nil
}
