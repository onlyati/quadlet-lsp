package completion

import (
	"testing"

	"code.thinkaboutit.tech/pandora/systemd-file.gopack/encoding/systemd"
	"github.com/onlyati/quadlet-lsp/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_ListNewProperties tests if properties are popup during completion.
func Test_ListNewProperties(t *testing.T) {
	scenarios := []struct {
		input    string
		position systemd.NodePosition
		name     string
	}{
		{
			"[Container]\n",
			systemd.NodePosition{LineNumber: 1, Position: 0},
			"Simple completion",
		},
		{
			"[Container]\nImage=foo.bar\n",
			systemd.NodePosition{LineNumber: 1, Position: 0},
			"Completion for keyword",
		},
		{
			"[Container]\n\nImage=foo.bar\n\n[Unit]\n",
			systemd.NodePosition{LineNumber: 1, Position: 0},
			"Completion mid-file",
		},
		{
			"[Container]\n\nImage=foo.bar\n\n[Unit]\n",
			systemd.NodePosition{LineNumber: 2, Position: 0},
			"Completion mid empty line",
		},
		{
			"[Container]\nImage=foo.bar\n",
			systemd.NodePosition{LineNumber: 2, Position: 0},
			"Last line completion",
		},
	}

	for i, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			p := systemd.NewParserFromMemory("foo.container", scenario.input)
			require.Len(t, p.Errors, 0)

			s := NewCompletion(
				[]string{},
				"foo.container",
				scenario.position.LineNumber,
				scenario.position.Position,
				p.File,
				p.File.FindToken(scenario.position),
			)
			comps := s.RunCompletion(&utils.QuadletConfig{})
			assert.Greaterf(t, len(comps), 0, "did not found completions at %d", i)
		})
	}
}
