package engine

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"time"
)

const (
	crcLen       = 4
	timestampLen = 8
	keyLenLen    = 4
	valLenLen    = 4
	headerLen    = crcLen + timestampLen + keyLenLen + valLenLen
)

// Record represents a key-value pair. Its on-disk layout is:
//
//	[crc32:4B][timestamp:8B][key_len:4B][val_len:4B][key:NB][val:MB]
//
// where N = key_len, M = val_len
//
// A tombstone Record is represented with a zero val_len.
type Record struct {
	key       []byte
	val       []byte
	timestamp int64
	tombstone bool
}

func NewRecord(key []byte, val []byte) *Record {
	return &Record{key, val, time.Now().UnixMilli(), false}
}

func NewTombstoneRecord(key []byte) *Record {
	return &Record{key: key, timestamp: time.Now().UnixMilli(), tombstone: true}
}

// MarshalBinary implements the [encoding.BinaryMarshaler] interface
func (rec *Record) MarshalBinary() ([]byte, error) {
	var err error

	rec_len := crcLen + timestampLen + keyLenLen + valLenLen + len(rec.key)

	if !rec.tombstone {
		rec_len += len(rec.val)
	}

	buf := make([]byte, 0, rec_len)
	buf = append(buf, 0, 0, 0, 0)

	buf, err = binary.Append(buf, binary.LittleEndian, rec.timestamp)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	buf = binary.LittleEndian.AppendUint32(buf, uint32(len(rec.key)))
	if rec.tombstone {
		buf = binary.LittleEndian.AppendUint32(buf, 0)
	} else {
		buf = binary.LittleEndian.AppendUint32(buf, uint32(len(rec.val)))
	}

	buf = append(buf, rec.key...)
	if !rec.tombstone {
		buf = append(buf, rec.val...)
	}

	checksum := crc32.ChecksumIEEE(buf[crcLen:])
	binary.LittleEndian.PutUint32(buf[0:crcLen], checksum)

	return buf, nil
}

// UnmarshalBinary implements the [encoding.BinaryUnmarshaler] interface
func (rec *Record) UnmarshalBinary(data []byte) error {
	var err error
	var keyLen, valLen uint32

	storedChecksum := binary.LittleEndian.Uint32(data[0:crcLen])
	computedChecksum := crc32.ChecksumIEEE(data[crcLen:])

	if storedChecksum != computedChecksum {
		return errors.New(fmt.Sprintf("corrupted data record. computed (%x), stored (%x)", computedChecksum, storedChecksum))
	}

	keyLen = binary.LittleEndian.Uint32(data[12:16])
	valLen = binary.LittleEndian.Uint32(data[16:20])

	rec.timestamp, err = GetTimestamp(data[:headerLen])
	if err != nil {
		return err
	}

	rec.key = make([]byte, keyLen)
	copy(rec.key, data[20:])

	if valLen > 0 {
		rec.val = make([]byte, valLen)
		copy(rec.val, data[20+keyLen:])
		rec.tombstone = false
	} else {
		rec.tombstone = true
	}

	return nil
}

// TODO: len(header) == headerLen orelse return err
func GetRecordSize(header []byte) uint32 {
	keyLen := binary.LittleEndian.Uint32(header[12:16])
	valLen := binary.LittleEndian.Uint32(header[16:20])

	return uint32(headerLen) + keyLen + valLen
}

func GetKeySize(header []byte) uint32 {
	return binary.LittleEndian.Uint32(header[12:16])
}

func GetTimestamp(header []byte) (int64, error) {
	var timestamp int64

	_, err := binary.Decode(header[4:12], binary.LittleEndian, &timestamp)
	if err != nil {
		return 0, errors.New(fmt.Sprintf("cannot read timestamp, %v", err))
	}

	return timestamp, nil
}
