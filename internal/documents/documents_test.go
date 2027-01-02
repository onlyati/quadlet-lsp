package documents

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDocuments_ParsedWithText tests that the parsed content always belongs to
// the latest text.
func TestDocuments_ParsedWithText(t *testing.T) {
	docs := NewDocuments()

	docs.Add("file:///foo.container", "[Container]\nImage=old\n")
	docs.Add("file:///foo.container", "[Container]\nImage=new\n")

	quadlet := docs.ReadQuadlet("file:///foo.container")
	require.Len(t, quadlet.Sections, 1)
	require.Len(t, quadlet.Sections[0].Assignments, 1)
	assert.Equal(t, "new", *quadlet.Sections[0].Assignments[0].Value.Value)
}

// TestDocuments_NotOpen tests that reading a closed or unknown document does
// not cause panic.
func TestDocuments_NotOpen(t *testing.T) {
	docs := NewDocuments()
	docs.Add("file:///foo.container", "[Container]\n")
	docs.Delete("file:///foo.container")

	assert.Empty(t, docs.ReadQuadlet("file:///foo.container").Sections)
	assert.Empty(t, docs.ReadLexerTokens("file:///foo.container"))
}

// TestDocuments_ParallelChanges tests that multiple files can be changed and
// read at the same time.
func TestDocuments_ParallelChanges(t *testing.T) {
	docs := NewDocuments()
	var wg sync.WaitGroup

	for f := range 4 {
		uri := fmt.Sprintf("file:///%d.container", f)
		wg.Go(func() {
			for i := range 50 {
				docs.Add(uri, fmt.Sprintf("[Container]\nImage=%d\n", i))
			}
		})
		wg.Go(func() {
			for range 50 {
				docs.ReadQuadlet(uri)
				docs.ReadLexerTokens(uri)
			}
		})
	}
	wg.Wait()

	for f := range 4 {
		quadlet := docs.ReadQuadlet(fmt.Sprintf("file:///%d.container", f))
		assert.Equal(t, "49", *quadlet.Sections[0].Assignments[0].Value.Value)
	}
}

// BenchmarkDocuments_Add shows the cost of a change in a 200 lines long file.
func BenchmarkDocuments_Add(b *testing.B) {
	docs := NewDocuments()
	text := "[Container]\n" + strings.Repeat("Environment=FOO=bar\n", 200)
	for i := 0; b.Loop(); i++ {
		docs.Add("file:///foo.container", fmt.Sprintf("%s# %d\n", text, i))
	}
}
