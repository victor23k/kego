package engine

import (
	"container/heap"
	"slices"
	"strings"
)

type KeyedDir struct {
	fileId uint64
	dir    Dir
	key    string
}

// An Item is something we manage in a priority queue.
type Item struct {
	value    KeyedDir
	priority int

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
	fileId := segment[0].fileId // invariant: the segment contains dirs from the same file

	for _, kd := range segment {
		aux[kd.key] = kd.dir
	}

	compacted := make([]KeyedDir, 0, len(aux))

	for k, d := range aux {
		compacted = append(compacted, KeyedDir{fileId: fileId, dir: d, key: k})
	}

	return compacted
}

// sort returns a sorted ascending by key version of the segment.
func sort(segment []KeyedDir) {
	slices.SortFunc(segment, func(a, b KeyedDir) int {
		return strings.Compare(a.key, b.key)
	})
}

// Given N sorted lists (by ascending key order) of [key, dir] tuples
// merge them into a single sorted list of [key, dir] tuples.
// A greater n gives priority over a smaller one.
func merge(segments map[uint64][]*KeyedDir, writer func(kd *KeyedDir)) error {

	// Create a priority queue, put the items in it, and
	// establish the priority queue (heap) invariants.
	pq := make(PriorityQueue, len(segments))
	i := 0
	for fileId, segment := range segments {
		// pop first element from segment
		kd := segment[0]
		segment = segment[1:]

		// insert into pq
		pq[i] = &Item{
			value:    *kd,
			priority: int(fileId),
			index:    i,
		}
		i++
	}
	heap.Init(&pq)

	for len(segments) > 0 || pq.Len() > 0 {
		item := heap.Pop(&pq).(*Item)

		newPrio := item.priority
		fileId := uint64(newPrio)

		if len(segments) > 0 {
			segments[fileId] = pushIntoQueueFromSegment(&pq, segments[fileId])
			if len(segments[fileId]) == 0 {
				delete(segments, fileId)
			}
		}

		// write item to new file
		writer(&item.value)

		// remove rest of items with same key in the pqueue
		next := heap.Pop(&pq).(*Item)
		for pq.Len() > 0 && item.value.key == next.value.key {
			segment, ok := segments[next.value.fileId]
			if ok {
				segment = pushIntoQueueFromSegment(&pq, segment)
				if len(segment) == 0 {
					delete(segments, next.value.fileId)
				} else {
					segments[next.value.fileId] = segment
				}
			}

			next = heap.Pop(&pq).(*Item)
		}
		if item.value.key != next.value.key {
			heap.Push(&pq, next)
		}
	}

	return nil
}

func pushIntoQueueFromSegment(pq *PriorityQueue, segment []*KeyedDir) []*KeyedDir {
	kd := segment[0]
	segment = segment[1:]

	newItem := &Item{
		value:    *kd,
		priority: int(kd.fileId),
	}
	heap.Push(pq, newItem)

	return segment
}
