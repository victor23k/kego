package engine

import (
	"reflect"
	"testing"
)

func Test_merge(t *testing.T) {
	segment1 := Segment{
		fileId: 1,
		tuples: []KeyedDir{
			KeyedDir{
				key: "A",
				dir: Dir{recordSize: 5},
			},
			KeyedDir{
				key: "B",
				dir: Dir{recordSize: 3},
			},
			KeyedDir{
				key: "C",
				dir: Dir{recordSize: 7},
			},
		},
	}

	segment2 := Segment{
		fileId: 2,
		tuples: []KeyedDir{
			KeyedDir{
				key: "B",
				dir: Dir{recordSize: 10},
			},
			KeyedDir{
				key: "C",
				dir: Dir{recordSize: 6},
			},
			KeyedDir{
				key: "D",
				dir: Dir{recordSize: 14},
			},
		},
	}

	segment3 := Segment{
		fileId: 3,
		tuples: []KeyedDir{
			KeyedDir{
				key: "A",
				dir: Dir{recordSize: 15},
			},
			KeyedDir{
				key: "C",
				dir: Dir{recordSize: 9},
			},
			KeyedDir{
				key: "D",
				dir: Dir{recordSize: 21},
			},
		},
	}

	segments := []Segment{
		segment1,
		segment2,
		segment3,
	}

	tuples := make([]KeyedDir, 0, 4)
	merge(segments, func(kd *KeyedDir) error {
		tuples = append(tuples, *kd)
		return nil
	})

	result := Segment{tuples: tuples}

	expected := Segment{
		tuples: []KeyedDir{
			KeyedDir{
				key: "A",
				dir: Dir{recordSize: 15},
			},
			KeyedDir{
				key: "B",
				dir: Dir{recordSize: 10},
			},
			KeyedDir{
				key: "C",
				dir: Dir{recordSize: 9},
			},
			KeyedDir{
				key: "D",
				dir: Dir{recordSize: 21},
			},
		},
	}

	if !reflect.DeepEqual(result, expected) {
		t.Error("merged segments do not match\n Actual:", result,
			"\nExpected:", expected)
	}
}

func Test_compact(t *testing.T) {
	segment := Segment{
		tuples: []KeyedDir{
			KeyedDir{
				key: "A",
				dir: Dir{recordSize: 23},
			},
			KeyedDir{
				key: "B",
				dir: Dir{recordSize: 23},
			},
			KeyedDir{
				key: "C",
				dir: Dir{recordSize: 9},
			},
			KeyedDir{
				key: "C",
				dir: Dir{recordSize: 5},
			},
			KeyedDir{
				key: "C",
				dir: Dir{recordSize: 23},
			},
			KeyedDir{
				key: "D",
				dir: Dir{recordSize: 21},
			},
			KeyedDir{
				key: "D",
				dir: Dir{recordSize: 23},
			},
		},
	}

	expected := []KeyedDir{
		KeyedDir{
			key: "A",
			dir: Dir{recordSize: 23},
		},
		KeyedDir{
			key: "B",
			dir: Dir{recordSize: 23},
		},
		KeyedDir{
			key: "C",
			dir: Dir{recordSize: 23},
		},
		KeyedDir{
			key: "D",
			dir: Dir{recordSize: 23},
		},
	}

	result := compact(segment.tuples)
	sort(result)

	if !reflect.DeepEqual(result, expected) {
		t.Error("compacted segments do not match\n Actual:", result,
			"\nExpected:", expected)
	}
}

func Test_sort(t *testing.T) {
	segment := Segment{
		tuples: []KeyedDir{
			KeyedDir{
				key: "C",
				dir: Dir{recordSize: 23},
			},
			KeyedDir{
				key: "D",
				dir: Dir{recordSize: 23},
			},
			KeyedDir{
				key: "B",
				dir: Dir{recordSize: 23},
			},
			KeyedDir{
				key: "A",
				dir: Dir{recordSize: 23},
			},
		},
	}

	expected := Segment{
		tuples: []KeyedDir{
			KeyedDir{
				key: "A",
				dir: Dir{recordSize: 23},
			},
			KeyedDir{
				key: "B",
				dir: Dir{recordSize: 23},
			},
			KeyedDir{
				key: "C",
				dir: Dir{recordSize: 23},
			},
			KeyedDir{
				key: "D",
				dir: Dir{recordSize: 23},
			},
		},
	}

	sort(segment.tuples)

	if !reflect.DeepEqual(segment, expected) {
		t.Error("sorted segments do not match", segment, expected)
	}
}
