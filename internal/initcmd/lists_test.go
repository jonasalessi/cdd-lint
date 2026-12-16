package initcmd

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCleanListTrimsAndDropsEmptiesAndRepeatsInOrder(t *testing.T) {
	got := cleanList([]string{" @b/", "", "@a/ ", "@b/", "  ", "@c/", "@a/"})
	assert.Equal(t, []string{"@b/", "@a/", "@c/"}, got)
}

func TestCleanListOfManyEntriesEndsQuickly(t *testing.T) {
	items := make([]string, 0, 400_000)
	for i := range 200_000 {
		items = append(items, fmt.Sprintf("@p%d/", i))
	}
	items = append(items, items...)
	done := make(chan []string, 1)
	go func() { done <- cleanList(items) }()
	select {
	case got := <-done:
		assert.Len(t, got, 200_000)
		assert.Equal(t, []string{"@p0/", "@p199999/"}, []string{got[0], got[len(got)-1]})
	case <-time.After(5 * time.Second):
		t.Fatal("cleaning 400,000 entries did not end")
	}
}
