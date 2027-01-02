package syntax

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func TestQSR013_Valid(t *testing.T) {
	cases := []struct{ name, text string }{
		{"test1.container", "[Container]\nVolume=data1.volume:/app:r\nVolume=data2.volume:/data/:rw"},
		{"test2.pod", "[Pod]\nVolume=data1.volume:/app:r\nVolume=data2.volume:/data/:rw"},
		{"test2.build", "[Build]\nVolume=data1.volume:/app:r\nVolume=data2.volume:/data/:rw"},
		{"test2.build", "[Build]\nVolume=data@%i.volume:/app:r\nVolume=data@test.volume:/data/:rw"},
	}

	for _, c := range cases {
		diags := runRule(t, qsr013, files{
			"data1.volume": "[Volume]",
			"data2.volume": "[Volume]",
			"data@.volume": "[Volume]",
			c.name:         c.text,
		}, c.name, nil)
		assert.Empty(t, diags, c.text)
	}
}

func TestQSR013_Invalid(t *testing.T) {
	cases := []struct{ name, text string }{
		{"test1.container", "[Container]\nVolume=data1.volume:/app:r\nVolume=data2.volume:/data/:rw"},
		{"test2.pod", "[Pod]\nVolume=data1.volume:/app:r\nVolume=data2.volume:/data/:rw"},
		{"test2.build", "[Build]\nVolume=data1.volume:/app:r\nVolume=data2.volume:/data/:rw"},
	}

	for _, c := range cases {
		diags := runRule(t, qsr013, files{c.name: c.text}, c.name, nil)
		require.Equal(t, []string{
			"Volume file does not exists: data1.volume",
			"Volume file does not exists: data2.volume",
		}, messages(diags), c.text)

		// Only the name of the volume is marked
		assert.Equal(t, protocol.Range{
			Start: protocol.Position{Line: 1, Character: 7},
			End:   protocol.Position{Line: 1, Character: 19},
		}, diags[0].Range)
	}
}
