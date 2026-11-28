//go:build migrated_fynedo

package async_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2/internal/async"
)

// TestMap_CompactReleasesPeakSpace checks that a map which held a burst of
// entries gives their space back once they are deleted and it is compacted.
// A Go map keeps the space of its peak, so without Compact a cache that once
// held a burst holds that much memory for the life of the program.
func TestMap_CompactReleasesPeakSpace(t *testing.T) {
	const burst = 200_000
	m := async.Map[int, *int]{}
	for i := range burst {
		m.Store(i, nil)
	}
	for i := 10; i < burst; i++ {
		m.Delete(i)
	}
	peakHeld := heapInUse()

	m.Compact()

	freed := peakHeld - heapInUse()
	// Each slot of a map[any]*int is at least 24 bytes, so the burst's space is
	// several MB; half of it is a margin for the runtime's own noise.
	assert.Greater(t, freed, int64(burst*24/2), "compacting freed %d bytes", freed)
	assert.Equal(t, 10, m.Len())
	runtime.KeepAlive(&m)
}

// TestMap_CompactLeavesSmallMaps checks that a map whose peak was small is not
// copied, so a sweep of a small cache costs nothing.
func TestMap_CompactLeavesSmallMaps(t *testing.T) {
	m := async.Map[int, int]{}
	for i := range 100 {
		m.Store(i, i)
	}
	for i := range 99 {
		m.Delete(i)
	}

	assert.Equal(t, 0.0, testing.AllocsPerRun(10, m.Compact))
	assert.Equal(t, 1, m.Len())
}

func heapInUse() int64 {
	runtime.GC()
	var s runtime.MemStats
	runtime.ReadMemStats(&s)
	return int64(s.HeapInuse)
}
