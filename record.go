package kego

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"time"
)

// Record represents a key-value pair. Its on-disk layout is:
//
//	[crc32:4B][timestamp:8B][key_len:4B][val_len:4B][key:NB][val:MB]
//
// where N = key_len, M = val_len
type Record struct {
	key       []byte
	val       []byte
	timestamp int64
}

func NewRecord(key []byte, val []byte) *Record {
	return &Record{key, val, time.Now().UnixMilli()}
}

// MarshalBinary implements the [encoding.BinaryMarshaler] interface
func (rec *Record) MarshalBinary() ([]byte, error) {
	var err error
	rec_len := 4 + 8 + 4 + 4 + len(rec.key) + len(rec.val)
	buf := make([]byte, 0, rec_len)
	buf = append(buf, 0, 0, 0, 0)

	buf, err = binary.Append(buf, binary.LittleEndian, rec.timestamp)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	buf = binary.LittleEndian.AppendUint32(buf, uint32(len(rec.key)))
	buf = binary.LittleEndian.AppendUint32(buf, uint32(len(rec.val)))

	buf = append(buf, rec.key...)
	buf = append(buf, rec.val...)

	checksum := crc32.ChecksumIEEE(buf[4:])
	binary.LittleEndian.PutUint32(buf[0:4], checksum)

	return buf, nil
}

// UnmarshalBinary implements the [encoding.BinaryMarshaler] interface
func (rec *Record) UnmarshalBinary(data []byte) error {
	var err error
	var keyLen, valLen uint32

	storedChecksum := binary.LittleEndian.Uint32(data[0:4])
	computedChecksum := crc32.ChecksumIEEE(data[4:])

	if storedChecksum != computedChecksum {
		return errors.New(fmt.Sprintf("corrupted data record"))
	}

	keyLen = binary.LittleEndian.Uint32(data[12:16])
	valLen = binary.LittleEndian.Uint32(data[16:20])

	_, err = binary.Decode(data[4:12], binary.LittleEndian, &rec.timestamp)
	if err != nil {
		return errors.New(fmt.Sprintf("cannot read timestamp, %v", err))
	}

	rec.key = make([]byte, keyLen)
	copy(rec.key, data[20:])
	rec.val = make([]byte, valLen)
	copy(rec.val, data[20+keyLen:])

	return nil
}
