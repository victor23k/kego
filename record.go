package kego

import (
	"encoding/binary"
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
func (rec Record) MarshalBinary() ([]byte, error) {
	var err error
	rec_len := 4 + 8 + 4 + 4 + len(rec.key) + len(rec.val)
	buf := make([]byte, 0, rec_len)
	buf = append(buf, 0, 0, 0, 0)

	buf, err = binary.Append(buf, binary.LittleEndian, rec.timestamp)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	buf, err = binary.Append(buf, binary.LittleEndian, uint32(len(rec.key)))
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	buf, err = binary.Append(buf, binary.LittleEndian, uint32(len(rec.val)))
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	buf = append(buf, rec.key...)
	buf = append(buf, rec.val...)

	checksum := crc32.ChecksumIEEE(buf[4:])
	binary.Encode(buf[0:4], binary.LittleEndian, checksum)

	return buf, nil
}
