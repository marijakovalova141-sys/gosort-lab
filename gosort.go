// Marija Kovalova 241RWC028
// Resources used: <every AI tool, website and book you used; details in comments where you used them>
//   - Claude (Anthropic), model Claude Sonnet 5.5, via claude.ai, 11 December 2026.
//     I asked for small generic example snippets of Go techniques on unrelated
//     problems (not solutions to this lab). I used them as a reference and
//     rewrote the code for this assignment myself. Details are in the comments
//     above the functions where I used them. Link: https://claude.ai/share/04733d30-0366-44dc-8ad0-d9d954bda687
//   - Tour of Go (https://go.dev/tour)

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Marija"
	StudentSurname = "Kovalova"
	StudentID      = "241RWC028"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4. 
// Idea for rounding up a square root with math.Ceil/math.Sqrt came from
// an example by Claude (Anthropic, 11.12.2026); I adapted it to ChunkCount.                             (grade 4)
func ChunkCount(n int) int {
	// TODO
	k := 0
	for k*k < n {
		k++
	}
	if k < 4 {
		return 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// Idea for sharing the remainder between the first groups (base size + extra)
// came from an example by Claude (Anthropic, 11.12.2026); I wrote the code myself.
func SplitChunks(nums []int, k int) [][]int {
	// TODO
	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		length := size
		if i < extra {
			length++
		}
		chunks[i] = nums[start : start+length : start+length]
		start += length
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
// Two-index merge idea from an example by Claude (Anthropic, 11.12.2026);
// I wrote this version myself.
func MergeTwo(a, b []int) []int {
	// TODO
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
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// TODO
	if len(chunks) == 0 {
		return nil
	}
	level := chunks
	for len(level) > 1 {
		var next [][]int
		for i := 0; i+1 < len(level); i += 2 {
			next = append(next, MergeTwo(level[i], level[i+1]))
		}
		if len(level)%2 == 1 {
			next = append(next, level[len(level)-1])
		}
		level = next
	}
	return MergeTwo(level[0], nil)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// sync.WaitGroup pattern from the assignment text and an example by
// Claude (Anthropic, 11.12.2026).
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// TODO
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// TODO
	data := append([]int(nil), nums...)
	k := ChunkCount(len(data))
	chunks := SplitChunks(data, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// Line-by-line parsing with line numbers in errors: idea from an example by
// Claude (Anthropic, 11.12.2026), adapted by me.
func ParseNumbers(text string) ([]int, error) {
	// TODO
	var nums []int
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
