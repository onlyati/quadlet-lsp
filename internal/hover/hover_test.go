package hover

import (
	"path"
	"testing"

	"code.thinkaboutit.tech/pandora/systemd-file.gopack/encoding/systemd"
	"github.com/onlyati/quadlet-lsp/internal/testutils"
	"github.com/stretchr/testify/assert"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func TestHandlePropertyHover(t *testing.T) {
	content := `[Container]
AppArmor=foo
`
	tmpDir := t.TempDir()
	testutils.CreateTempFile(t, tmpDir, "foo.container", content)
	p := systemd.NewParser(path.Join(tmpDir, "foo.container"))
	tokenInfo := p.File.FindToken(systemd.NodePosition{
		LineNumber: 1,
		Position:   3,
	})

	info := HoverInformation{
		RootDir:   tmpDir,
		Level:     2,
		TokenInfo: tokenInfo,
	}

	hoverValue := HoverFunction(info)

	assert.NotNil(t, hoverValue, "return nil hover value")

	switch v := hoverValue.Contents.(type) {
	case protocol.MarkupContent:
		expected := "**AppArmor**\n\nSets the apparmor confinement profile for the container. A value of `unconfined` turns off apparmor confinement."
		assert.Equal(t, expected, v.Value, "unexpected content")
	default:
		assert.Fail(t, "hoverValue content is not protocol.MarkupContent")
	}
}

// TestHoverSystemdSpecifier tests that the specifier hover is reached from the
// value, and a cursor beyond the end of the line does not cause panic.
func TestHoverSystemdSpecifier(t *testing.T) {
	line := "Label=home=%h"
	p := systemd.NewParserFromMemory("foo.container", "[Container]\n"+line+"\n")

	hoverAt := func(position uint32) *protocol.Hover {
		return HoverFunction(HoverInformation{
			TokenInfo: p.File.FindToken(systemd.NodePosition{
				LineNumber: 1,
				Position:   position,
			}),
			Line:              line,
			CharacterPosition: position,
		})
	}

	assert.NotNil(t, hoverAt(11), "expected specifier hover")
	assert.Nil(t, hoverAt(8), "unexpected hover")
	assert.Nil(t, hoverAt(uint32(len(line))), "unexpected hover at the end of line")
	assert.Nil(t, hoverAt(100), "unexpected hover beyond the line")
}
