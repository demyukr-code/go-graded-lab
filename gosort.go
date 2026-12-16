// Kristina Deminska 251ADB152
// Resources used: Claude (claude.ai) - https://claude.ai/share/c52c2b69-6483-4821-a381-864d06bd230d

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Kristina"
	StudentSurname = "Deminska"
	StudentID      = "251ADB152"
)

// AI (Claude): prompt "Complete my Go graded lab..." Link: https://claude.ai/share/c52c2b69-6483-4821-a381-864d06bd230d
// ChunkCount returns ceil(sqrt(n)), but never fewer than 4.
// It uses only integer arithmetic, so there are no floating-point
// rounding errors for perfect squares.
func ChunkCount(n int) int {
	k := 0
	for k*k < n {
		k++
	}
	if k < 4 {
		k = 4
	}
	return k
}

// AI (Claude): prompt "Complete my Go graded lab..." Link: https://claude.ai/share/c52c2b69-6483-4821-a381-864d06bd230d
// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1 and the larger chunks come first.
// The chunks are sub-slices of nums (no copying), and each one has its
// capacity limited to its own length, so chunks never overlap.
func SplitChunks(nums []int, k int) [][]int {
	if k < 1 {
		k = 1
	}
	n := len(nums)
	base := n / k  // every chunk gets at least this many numbers
	extra := n % k // the first `extra` chunks get one more
	chunks := make([][]int, 0, k)
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		chunks = append(chunks, nums[start:end:end])
		start = end
	}
	return chunks
}

// AI (Claude): prompt "Complete my Go graded lab..." Link: https://claude.ai/share/c52c2b69-6483-4821-a381-864d06bd230d
// MergeTwo merges two sorted slices into a NEW sorted slice.
// It only reads a and b, so neither input is modified.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	// At most one of these still has elements; they are already sorted.
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// AI (Claude): prompt "Complete my Go graded lab..." Link: https://claude.ai/share/c52c2b69-6483-4821-a381-864d06bd230d
// MergeAll merges any number of sorted chunks into one new sorted slice.
// It merges neighbouring pairs round by round (like a tournament), so
// every number is copied about log2(len(chunks)) times instead of
// len(chunks) times.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		return MergeTwo(chunks[0], nil) // still return a new slice
	}
	level := chunks
	for len(level) > 1 {
		next := make([][]int, 0, (len(level)+1)/2)
		for i := 0; i < len(level); i += 2 {
			if i+1 < len(level) {
				next = append(next, MergeTwo(level[i], level[i+1]))
			} else {
				next = append(next, level[i]) // odd one out waits a round
			}
		}
		level = next
	}
	return level[0]
}

// AI (Claude): prompt "Complete my Go graded lab..." Link: https://claude.ai/share/c52c2b69-6483-4821-a381-864d06bd230d
// SortChunks calls sortFn on every chunk, each in its own goroutine,
// all at the same time, and returns only after all of them have finished.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // before starting the goroutine, so Wait cannot miss it
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// AI (Claude): prompt "Complete my Go graded lab..." Link: https://claude.ai/share/c52c2b69-6483-4821-a381-864d06bd230d
// ConcurrentSort returns a sorted copy of nums and leaves nums unchanged.
func ConcurrentSort(nums []int) []int {
	work := make([]int, len(nums))
	copy(work, nums) // chunks are sub-slices, so they must point into a copy
	k := ChunkCount(len(work))
	chunks := SplitChunks(work, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// AI (Claude): prompt "Complete my Go graded lab..." Link: https://claude.ai/share/c52c2b69-6483-4821-a381-864d06bd230d
// ParseNumbers reads one integer per line. Spaces, tabs and \r around a
// line are trimmed and blank lines are skipped. The first invalid line
// gives an error that names its line number (first line = 1).
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	for i, line := range strings.Split(text, "\n") {
		s := strings.Trim(line, " \t\r")
		if s == "" {
			continue
		}
		v, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, s)
		}
		nums = append(nums, v)
	}
	return nums, nil
}
