// Package hover
//
// This package contains hover actions and reactions for them.
package hover

import (
	"strings"

	"code.thinkaboutit.tech/pandora/systemd-file.gopack/encoding/systemd"
	"github.com/onlyati/quadlet-lsp/internal/data"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

type HoverInformation struct {
	RootDir           string
	TokenInfo         systemd.FindTokenOutput
	Level             int
	Line              string            // The line where the cursor is
	CharacterPosition protocol.UInteger // Cursor position within the line
}

func HoverFunction(info HoverInformation) *protocol.Hover {
	switch info.TokenInfo.CurrentNode.(type) {
	case *systemd.AssignNode:
		return handlePropertyHover(info)
	case *systemd.ValueNode:
		// Check if cursor on systemd specifier
		if hoverValue := handleSystemSpecifier(info); hoverValue != nil {
			return hoverValue
		}
		return handleValueHover(info)
	}
	return nil
}

func handlePropertyHover(info HoverInformation) *protocol.Hover {
	if len(info.TokenInfo.ParentNodes) == 0 {
		return nil
	}
	section, ok := info.TokenInfo.ParentNodes[0].(*systemd.SectionNode)
	if !ok {
		return nil
	}
	keyword, ok := info.TokenInfo.CurrentNode.(*systemd.AssignNode)
	if !ok {
		return nil
	}

	sectionValue := strings.TrimPrefix(*section.Text, "[")
	sectionValue = strings.TrimSuffix(sectionValue, "]")
	for _, item := range data.PropertiesMap[sectionValue] {
		if *keyword.Name == item.Label {
			return &protocol.Hover{
				Contents: protocol.MarkupContent{
					Kind:  protocol.MarkupKindMarkdown,
					Value: "**" + item.Label + "**\n\n" + strings.Join(item.Hover, "\n"),
				},
				Range: &protocol.Range{
					Start: protocol.Position{
						Line:      keyword.StartPos.LineNumber,
						Character: keyword.StartPos.Position,
					},
					End: protocol.Position{
						Line:      keyword.EndPos.LineNumber,
						Character: keyword.EndPos.Position,
					},
				},
			}
		}
	}

	return nil
}

func handleValueHover(info HoverInformation) *protocol.Hover {
	handlerMap := map[string]func(HoverInformation) *protocol.Hover{
		"UserNS":  handleValueUserNS,
		"Volume":  handleValueVolume,
		"Secret":  handleValueSecret,
		"Pod":     handleValuePod,
		"Network": handleValueNetwork,
	}
	keyword, ok := info.TokenInfo.ParentNodes[0].(*systemd.AssignNode)
	if !ok {
		return nil
	}

	fn, found := handlerMap[*keyword.Name]
	if found {
		return fn(info)
	}

	return nil
}
