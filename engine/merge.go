// The Item and PriorityQueue code in this file is derived from an example
// published by the Go project (https://go.dev/) and contains modifications.
//
// Copyright 2009 The Go Authors.
// Licensed under the BSD 3-Clause License.
// See THIRD_PARTY_LICENSES/Go-BSD-3-Clause.txt.

package engine

import (
	"container/heap"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
)

type CompactionTask struct {
	oldFiles []*LogFile
	newFile  *LogFile
}

type CompletedCompaction struct {
	oldFileIds []uint64
	newKeydir  *Keydir
	newFile    *LogFile
}

type CompactionManager struct {
	tasks     chan CompactionTask
	completed chan CompletedCompaction
}

func NewCompactionManager(completed chan CompletedCompaction) *CompactionManager {
	c := &CompactionManager{}
	c.tasks = make(chan CompactionTask)
	c.completed = completed
	go c.CompactionScheduler()
	return c
}

func (c *CompactionManager) ScheduleCompaction(compactionFile *LogFile, oldFiles []*LogFile) {
	task := CompactionTask{
		oldFiles: oldFiles,
		newFile:  compactionFile,
	}
	c.tasks <- task
}

func (c *CompactionManager) CompactionScheduler() {
	for {
		select {
		case task := <-c.tasks:
			go c.compactAndMergeSegments(task)
		}
	}
}

func (c *CompactionManager) compactAndMergeSegments(task CompactionTask) {
	segmentChan := make(chan Segment, len(task.oldFiles))
	segments := make([]Segment, len(task.oldFiles))
	for _, file := range task.oldFiles {
		go compactFile(file, segmentChan) // compact and sort each file
	}

	for i := 0; i < len(task.oldFiles); i++ {
		segments[i] = <-segmentChan
	}

	// slog.Info("inner compact-merge task", "segments", fmt.Sprintf("%v", segments))

	newKeydir := NewKeydir(task.newFile.fileId)

	merge(segments, func(kd *KeyedDir) error {
		// read record from old file
		var oldFile *LogFile

		for _, file := range task.oldFiles {
			if file.fileId == kd.dir.fileId {
				oldFile = file
				break
			}
		}

		record, err := oldFile.Fetch(&kd.dir)
		if err != nil {
			return err
		}
		// append record to new file

		byteRecord, err := record.MarshalBinary()
		if err != nil {
			return err
		}
		newDir, err := task.newFile.Append(byteRecord)
		if err != nil {
			return err
		}

		// store new Dir in new Keydir
		newKeydir.Set(record.key, *newDir)
		return nil
	})

	oldFileIds := make([]uint64, len(task.oldFiles))
	for i, file := range task.oldFiles {
		oldFileIds[i] = file.fileId
	}
	completedCompaction := CompletedCompaction{
		newKeydir:  newKeydir,
		newFile:    task.newFile,
		oldFileIds: oldFileIds,
	}

	c.completed <- completedCompaction
}

func compactFile(file *LogFile, segments chan Segment) {
	slog.Info(fmt.Sprintf("starting compaction of file %v", file.fileId))
	segment := make([]KeyedDir, 0, 1000)
	file.Scan(func(key []byte, dir *Dir) {
		segment = append(segment, KeyedDir{dir: *dir, key: string(key)})
	})

	segment = compact(segment)
	sort(segment)
	segments <- Segment{fileId: file.fileId, tuples: segment}
}

type Segment struct {
	fileId uint64
	tuples []KeyedDir
}

type KeyedDir struct {
	dir Dir
	key string
}

// An Item is something we manage in a priority queue.
type Item struct {
	value    KeyedDir
	priority int // equals fileId

	// The index is needed by update and is maintained by the heap.Interface methods.
	index int
}

// A PriorityQueue implements heap.Interface and holds Items.
type PriorityQueue []*Item

func (pq PriorityQueue) Len() int { return len(pq) }

// Less returns the smallest key with the highest priority.
func (pq PriorityQueue) Less(i, j int) bool {
	if pq[i].value.key == pq[j].value.key {
		return pq[i].priority > pq[j].priority
	}

	return pq[i].value.key < pq[j].value.key
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*Item)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // don't stop the GC from reclaiming the item eventually
	item.index = -1 // for safety
	*pq = old[0 : n-1]
	return item
}

// update modifies the priority and value of an Item in the queue.
func (pq *PriorityQueue) update(item *Item, value KeyedDir, priority int) {
	item.value = value
	item.priority = priority
	heap.Fix(pq, item.index)
}

// compact deduplicates a list of [key, dir] tuples where duplicates
// share the same key by keeping the latest entry.
func compact(segment []KeyedDir) []KeyedDir {
	aux := map[string]Dir{}
	if len(segment) == 0 {
		return segment
	}

	for _, kd := range segment {
		aux[kd.key] = kd.dir
	}

	compacted := make([]KeyedDir, 0, len(aux))

	for k, d := range aux {
		compacted = append(compacted, KeyedDir{dir: d, key: k})
	}

	return compacted
}

// sort sorts the slice ascending by key version of the segment.
func sort(segment []KeyedDir) {
	slices.SortFunc(segment, func(a, b KeyedDir) int {
		return strings.Compare(a.key, b.key)
	})
}

// Given N sorted lists (by ascending key order) of [key, dir] tuples
// merge them into a single sorted list of [key, dir] tuples.
// A greater n gives priority over a smaller one.
func merge(segments []Segment, writer func(kd *KeyedDir) error) error {

	// Create a priority queue, put the items in it, and
	// establish the priority queue (heap) invariants.
	pq := make(PriorityQueue, 0, len(segments))
	segmentsMap := make(map[uint64]Segment, len(segments))
	i := 0
	for _, segment := range segments {
		if len(segment.tuples) == 0 {
			continue
		}

		// pop first element from segment
		kd := segment.tuples[0]
		segment.tuples = segment.tuples[1:]

		// insert into pq
		pq = append(pq, &Item{
			value:    kd,
			priority: int(segment.fileId),
			index:    i,
		})

		if len(segment.tuples) > 1 {
			segmentsMap[segment.fileId] = segment
		}
		i += 1
	}
	if len(segmentsMap) == 0 {
		slog.Error("wrote nothing", "segments", len(segments))
		return errors.New("wrote nothing")
	}
	heap.Init(&pq)

	var item, next *Item
	for pq.Len() > 0 {
		// 1. pop smallest key with highest priority
		item = heap.Pop(&pq).(*Item)

		// 2. write item to new file
		_ = writer(&item.value)

		// 3. remove same keys with lower priority
		poppedIds := make([]uint64, 0, len(segments)) // keys are unique within a segment
		poppedIds = append(poppedIds, uint64(item.priority))

		for pq.Len() > 0 {
			next = heap.Pop(&pq).(*Item)
			if item.value.key != next.value.key {
				heap.Push(&pq, next)
				break
			}

			poppedIds = append(poppedIds, uint64(next.priority))
		}

		// 4. push from popped segments
		for _, poppedId := range poppedIds {
			seg, ok := segmentsMap[poppedId]
			if ok {
				segmentsMap[poppedId] = *pushIntoQueueFromSegment(&pq, &seg)
				if len(segmentsMap[poppedId].tuples) == 0 {
					delete(segmentsMap, poppedId)
				}
			}
		}
	}

	return nil
}

// pushIntoQueueFromSegment pops the head tuple from segment and pushes into
// the priority queue, returning the modified segment.
func pushIntoQueueFromSegment(pq *PriorityQueue, segment *Segment) *Segment {
	if len(segment.tuples) == 0 {
		return segment
	}

	kd := segment.tuples[0]
	segment.tuples = segment.tuples[1:]

	newItem := &Item{
		value:    kd,
		priority: int(segment.fileId),
	}
	heap.Push(pq, newItem)

	return segment
}
