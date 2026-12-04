package engine

import (
	"reflect"
	"testing"
)

func Test_merge(t *testing.T) {
	segment1 := []*KeyedDir{
		&KeyedDir{
			key:    "A",
			fileId: 1,
			dir:    Dir{recordSize: 5},
		},
		&KeyedDir{
			key:    "B",
			fileId: 1,
			dir:    Dir{recordSize: 3},
		},
		&KeyedDir{
			key:    "C",
			fileId: 1,
			dir:    Dir{recordSize: 7},
		},
	}

	segment2 := []*KeyedDir{
		&KeyedDir{
			key:    "B",
			fileId: 2,
			dir:    Dir{recordSize: 10},
		},
		&KeyedDir{
			key:    "C",
			fileId: 2,
			dir:    Dir{recordSize: 6},
		},
		&KeyedDir{
			key:    "D",
			fileId: 2,
			dir:    Dir{recordSize: 14},
		},
	}

	segment3 := []*KeyedDir{
		&KeyedDir{
			key:    "A",
			fileId: 3,
			dir:    Dir{recordSize: 15},
		},
		&KeyedDir{
			key:    "C",
			fileId: 3,
			dir:    Dir{recordSize: 9},
		},
		&KeyedDir{
			key:    "D",
			fileId: 3,
			dir:    Dir{recordSize: 21},
		},
	}

	segments := map[uint64][]*KeyedDir{
		1: segment1,
		2: segment2,
		3: segment3,
	}

	result := make([]KeyedDir, 0, 4)
	merge(segments, func(kd *KeyedDir) {
		result = append(result, *kd)
	})

	expected := []KeyedDir{
		KeyedDir{
			key:    "A",
			fileId: 3,
			dir:    Dir{recordSize: 15},
		},
		KeyedDir{
			key:    "B",
			fileId: 2,
			dir:    Dir{recordSize: 10},
		},
		KeyedDir{
			key:    "C",
			fileId: 3,
			dir:    Dir{recordSize: 9},
		},
		KeyedDir{
			key:    "D",
			fileId: 3,
			dir:    Dir{recordSize: 21},
		},
	}

	if !reflect.DeepEqual(result, expected) {
		t.Error("merged segments do not match", result, expected)
	}
}

func Test_compact(t *testing.T) {
	segment := []KeyedDir{
		KeyedDir{
			key:    "A",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
		KeyedDir{
			key:    "B",
			fileId: 2,
			dir:    Dir{recordSize: 23},
		},
		KeyedDir{
			key:    "C",
			fileId: 3,
			dir:    Dir{recordSize: 9},
		},
		KeyedDir{
			key:    "C",
			fileId: 3,
			dir:    Dir{recordSize: 5},
		},
		KeyedDir{
			key:    "C",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
		KeyedDir{
			key:    "D",
			fileId: 3,
			dir:    Dir{recordSize: 21},
		},
		KeyedDir{
			key:    "D",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
	}

	expected := []KeyedDir{
		KeyedDir{
			key:    "A",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
		KeyedDir{
			key:    "B",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
		KeyedDir{
			key:    "C",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
		KeyedDir{
			key:    "D",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
	}

	result := compact(segment)
	sort(result)

	if !reflect.DeepEqual(result, expected) {
		t.Error("compacted segments do not match", result, expected)
	}
}

func Test_sort(t *testing.T) {
	segment := []KeyedDir{
		KeyedDir{
			key:    "C",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
		KeyedDir{
			key:    "D",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
		KeyedDir{
			key:    "B",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
		KeyedDir{
			key:    "A",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
	}

	expected := []KeyedDir{
		KeyedDir{
			key:    "A",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
		KeyedDir{
			key:    "B",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
		KeyedDir{
			key:    "C",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
		KeyedDir{
			key:    "D",
			fileId: 3,
			dir:    Dir{recordSize: 23},
		},
	}

	sort(segment)

	if !reflect.DeepEqual(segment, expected) {
		t.Error("sorted segments do not match", segment, expected)
	}
}
