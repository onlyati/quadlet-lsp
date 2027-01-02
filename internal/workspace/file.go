// Package workspace gives a parsed view about all Quadlet files of a directory,
// where the drop-ins are merged into their Quadlet. Everything that is returned
// from here is shared, so it must be handled as read-only.
package workspace

import (
	"path/filepath"
	"slices"
	"strings"

	"code.thinkaboutit.tech/pandora/systemd-file.gopack/encoding/systemd"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// Property is one 'Name=Value' statement in a file.
type Property struct {
	Section    string         // Name of the section without brackets, for example: Container
	Name       string         // Text before the '='
	Value      string         // Text after the '=', multi-line values are joined
	Path       string         // The file that has this property
	Range      protocol.Range // Position of the whole statement
	ValueRange protocol.Range // Position of the value

	parts []systemd.Token // Parts of the value, more if it is a multi-line value
}

type Section struct {
	Name  string
	Path  string
	Range protocol.Range
}

// PartRange returns with the position of a text within the value. If it is not
// found in any line of the value, then it is the position of the whole value.
func (p Property) PartRange(text string) protocol.Range {
	for _, part := range p.parts {
		before, _, found := strings.Cut(part.Text, text)
		if !found {
			continue
		}
		start := position(part.StartPos)
		start.Character += systemd.Utf16Len(before)
		end := start
		end.Character += systemd.Utf16Len(text)
		return protocol.Range{Start: start, End: end}
	}
	return p.ValueRange
}

// File is a parsed file, it can be a Quadlet or a drop-in.
type File struct {
	Path       string
	Properties []Property // All properties in the order as they are in the file
	Sections   []Section
}

// ParseFile creates a File from text.
func ParseFile(path, text string) *File {
	return NewFile(path, systemd.NewParserFromMemory(path, text))
}

// NewFile creates a File from an already parsed content.
func NewFile(path string, parsed systemd.Parser) *File {
	file := &File{Path: filepath.Clean(path)}
	if parsed.File == nil {
		return file
	}

	// Tokens and assignments have the same order, so one iteration is enough
	tokens := parsed.LexerTokens
	for _, section := range parsed.File.Sections {
		name := strings.Trim(*section.Text, "[]")
		file.Sections = append(file.Sections, Section{
			Name: name,
			Path: file.Path,
			Range: protocol.Range{
				Start: position(section.StartPos),
				End:   position(section.EndPos),
			},
		})

		for _, assign := range section.Assignments {
			if assign.Name == nil || assign.Value == nil || assign.Value.Value == nil {
				continue
			}

			property := Property{
				Section: name,
				Name:    *assign.Name,
				Value:   *assign.Value.Value,
				Path:    file.Path,
				Range: protocol.Range{
					Start: position(assign.StartPos),
					End:   position(assign.Value.EndPos),
				},
				ValueRange: protocol.Range{
					Start: position(assign.Value.StartPos),
					End:   position(assign.Value.EndPos),
				},
			}

			for len(tokens) > 0 && before(tokens[0].StartPos, assign.Value.StartPos) {
				tokens = tokens[1:]
			}
			for len(tokens) > 0 && before(tokens[0].StartPos, assign.Value.EndPos) {
				if tokens[0].Type == systemd.TokenTypeValue {
					property.parts = append(property.parts, tokens[0])
				}
				tokens = tokens[1:]
			}

			file.Properties = append(file.Properties, property)
		}
	}

	return file
}

func (f *File) HasSection(section string) bool {
	for _, s := range f.Sections {
		if s.Name == section {
			return true
		}
	}
	return false
}

// All returns with the effective properties of this file only.
// See Unit.All for more details.
func (f *File) All(section string, names ...string) []Property {
	return effective([]*File{f}, section, names)
}

// Last returns with the effective property of this file only.
// See Unit.Last for more details.
func (f *File) Last(section, name string) (Property, bool) {
	return last(f.All(section, name))
}

// effective collects the properties. An empty value drops the values with same
// name that were specified before.
func effective(files []*File, section string, names []string) []Property {
	var result []Property
	for _, file := range files {
		for _, property := range file.Properties {
			if property.Section != section || !slices.Contains(names, property.Name) {
				continue
			}
			if property.Value == "" {
				kept := result[:0]
				for _, r := range result {
					if r.Name != property.Name {
						kept = append(kept, r)
					}
				}
				result = kept
				continue
			}
			result = append(result, property)
		}
	}
	return result
}

func last(properties []Property) (Property, bool) {
	if len(properties) == 0 {
		return Property{}, false
	}
	return properties[len(properties)-1], true
}

func position(p systemd.TokenPosition) protocol.Position {
	return protocol.Position{Line: p.LineNumber, Character: p.Position}
}

func before(a, b systemd.TokenPosition) bool {
	if a.LineNumber != b.LineNumber {
		return a.LineNumber < b.LineNumber
	}
	return a.Position < b.Position
}
