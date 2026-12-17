package engine

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"sync"
	"sync/atomic"
)

var KeyNotFound = errors.New("Key not found")

type Engine interface {
	Get(key []byte) ([]byte, error)
	Set(key []byte, value []byte) ([]byte, error)
	Delete(key []byte) error
	Close() error
}

type DB struct {
	nextFileId atomic.Uint64

	logManager *LogFileManager

	reader *LogReader

	index *Index

	// compaction is the writer and Get/Set operations are readers.
	logLock sync.RWMutex

	completedCompactions chan CompletedCompaction
	compactManager       *CompactionManager
}

func (db *DB) Close() error {
	return db.logManager.Close()
}

func NewDB(dirName string) *DB {
	err := os.Mkdir(dirName, 0750)
	if err != nil && !os.IsExist(err) {
		fmt.Fprint(os.Stderr, "Could not create storage log dir.")
		os.Exit(1)
	}

	db := &DB{}

	logReader, err := NewLogReader(dirName)
	activeFileId := logReader.MaxFileId()

	completedCompactions := make(chan CompletedCompaction)
	compactManager := NewCompactionManager(completedCompactions)

	logManager, err := NewLogFileManager(dirName, logReader, func() uint64 {
		return db.nextFileId.Add(1)
	}, compactManager)
	if err != nil {
		fmt.Fprint(os.Stderr, "could not create log manager.")
		os.Exit(1)
	}

	index, err := RecoverIndex(logReader)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	db.nextFileId.Store(activeFileId)
	db.logManager = logManager
	db.reader = logReader
	db.index = index
	db.completedCompactions = completedCompactions
	db.compactManager = compactManager

	go func() {
		slog.Info("starting compaction watcher")
		for c := range db.completedCompactions {
			slog.Info("compaction completed")
			db.processCompaction(c.oldFileIds, c.newKeydir, c.newFile)
		}
	}()

	return db
}

func (db *DB) Get(key []byte) ([]byte, error) {
	db.logLock.RLock()
	defer db.logLock.RUnlock()
	dir, ok := db.index.Get(key)
	if !ok {
		return nil, nil
	}

	record, err := db.reader.Fetch(&dir)
	if err != nil {
		return nil, fmt.Errorf("error retrieving key: %w", err)
	}

	if record.tombstone {
		return nil, nil
	}

	return record.val, nil
}

func (db *DB) Set(key []byte, val []byte) error {
	db.logLock.RLock()
	defer db.logLock.RUnlock()

	record := NewRecord(key, val)
	dir, err := db.logManager.Append(*record)
	if err != nil {
		return fmt.Errorf("error writing key: %w", err)
	}

	db.index.Set(key, *dir)

	if db.logManager.Rotate() {
		newKeydir := NewKeydir(db.nextFileId.Load())
		db.index.NewWriteKeydir(newKeydir)
	}

	return nil
}

func (db *DB) Delete(key []byte) error {
	db.logLock.Lock()
	defer db.logLock.Unlock()

	_, ok := db.index.Get(key)
	if !ok {
		return KeyNotFound
	}

	record := NewTombstoneRecord(key)
	dir, err := db.logManager.Append(*record)
	if err != nil {
		return fmt.Errorf("error deleting key: %w", err)
	}

	db.index.Set(key, *dir)

	return nil
}

func (db *DB) processCompaction(oldFileIds []uint64, newKeydir *Keydir, newLogFile *LogFile) {
	defer func() {
		slog.Info("finished compaction.", "compacted_id", newLogFile.fileId)
		db.logManager.CompactionFinished()
	}()

	slog.Info("processing compaction")
	newKeydirs := make([]*Keydir, 0, len(db.index.keydirs)-len(oldFileIds))
	for _, kd := range db.index.keydirs {
		if kd.fileId == newKeydir.fileId {
			newKeydirs = append(newKeydirs, newKeydir)
		} else if !slices.Contains(oldFileIds, kd.fileId) {
			newKeydirs = append(newKeydirs, kd)
		}
	}
	newIndex := &Index{keydirs: newKeydirs}

	newReadFiles := make(map[uint64]*LogFile)
	for fileId, logfile := range db.reader.files {
		if fileId == newLogFile.fileId {
			newReadFiles[fileId] = newLogFile
		} else if !slices.Contains(oldFileIds, fileId) {
			newReadFiles[fileId] = logfile
		}
	}
	newReader := &LogReader{
		files:     newReadFiles,
		directory: db.reader.directory,
	}

	oldReader := db.reader

	db.logLock.Lock()
	defer db.logLock.Unlock()

	db.index = newIndex
	db.reader = newReader
	db.logManager.r = newReader
	err := os.Rename(
		db.reader.directory+"/"+newLogFile.CompactionName(),
		db.reader.directory+"/"+newLogFile.Name())
	if err != nil {
		fmt.Fprintf(os.Stderr, "error renaming file: %v", err)
	}
	go func() {
		oldReader.Close()
		for _, fileId := range oldFileIds {
			err = os.Remove(db.reader.directory + "/" + LogFileName(fileId))
			if err != nil {
				fmt.Fprintf(os.Stderr, "could not remove file %v. %v\n", fileId, err)
			}
		}
	}()
}
