package systemd

import "strings"

type NodePosition = TokenPosition

type Node interface {
	String() string
}

type FindTokenOutput struct {
	CurrentNode Node
	ParentNodes []Node
}

// FileNode represents the whole Quadlet file.
type FileNode struct {
	Documents []*CommentNode
	Sections  []*SectionNode
	Trailing  []*CommentNode // Comments after the last statement
}

func (q *FileNode) String() string {
	strBuilder := strings.Builder{}

	for _, doc := range q.Documents {
		strBuilder.WriteString(doc.String())
	}

	for _, section := range q.Sections {
		strBuilder.WriteRune('\n')
		strBuilder.WriteString(section.String())
	}

	if len(q.Trailing) > 0 {
		strBuilder.WriteRune('\n')
		for _, doc := range q.Trailing {
			strBuilder.WriteString(doc.String())
		}
	}

	return strBuilder.String()
}

// FindToken method receives a position, a line number and an UTF-16 based
// position within the line as LSP uses it, then searches in the file and
// returns with the node where the position is.
//
//   - On a comment: CurrentNode is the comment. ParentNodes is the section if
//     the comment documents an assignment, else empty.
//   - On a section header: CurrentNode is the section, ParentNodes is empty.
//   - On a keyword (until the '=' sign): CurrentNode is the assignment,
//     ParentNodes is the section.
//   - After the '=' sign or on any line of a multi-line value: CurrentNode is
//     the value, ParentNodes are the assignment and the section.
//   - On the blank line after a value ending with continuation sign:
//     CurrentNode is nil, ParentNodes are the assignment and the section.
//   - Anywhere else after a section header: CurrentNode is nil, ParentNodes
//     is the section.
//   - Anywhere else before the first section: both are empty.
func (q *FileNode) FindToken(position NodePosition) FindTokenOutput {
	if q == nil {
		return FindTokenOutput{nil, nil}
	}

	// Comments are matched by their exact range
	for _, doc := range q.Documents {
		if position.inRange(doc.StartPos, doc.EndPos) {
			return FindTokenOutput{CurrentNode: doc}
		}
	}
	for _, doc := range q.Trailing {
		if position.inRange(doc.StartPos, doc.EndPos) {
			return FindTokenOutput{CurrentNode: doc}
		}
	}
	for _, section := range q.Sections {
		for _, doc := range section.Documents {
			if position.inRange(doc.StartPos, doc.EndPos) {
				return FindTokenOutput{CurrentNode: doc}
			}
		}
		for _, assignment := range section.Assignments {
			for _, doc := range assignment.Documents {
				if position.inRange(doc.StartPos, doc.EndPos) {
					return FindTokenOutput{CurrentNode: doc, ParentNodes: []Node{section}}
				}
			}
		}
	}

	// Every line belongs to the last section which started before
	var section *SectionNode
	for _, s := range q.Sections {
		if s.StartPos.LineNumber > position.LineNumber {
			break
		}
		section = s
	}
	if section == nil {
		return FindTokenOutput{nil, nil}
	}

	if position.inRange(section.StartPos, section.EndPos) {
		return FindTokenOutput{CurrentNode: section}
	}

	for _, assignment := range section.Assignments {
		value := assignment.Value

		if position.LineNumber == assignment.StartPos.LineNumber {
			if position.Position < assignment.StartPos.Position {
				break
			}
			if position.Position <= assignment.EndPos.Position {
				return FindTokenOutput{CurrentNode: assignment, ParentNodes: []Node{section}}
			}
			if value == nil {
				return FindTokenOutput{CurrentNode: nil, ParentNodes: []Node{assignment, section}}
			}
			return FindTokenOutput{CurrentNode: value, ParentNodes: []Node{assignment, section}}
		}

		if value == nil {
			continue
		}

		if position.LineNumber > assignment.StartPos.LineNumber && position.LineNumber <= value.EndPos.LineNumber {
			return FindTokenOutput{CurrentNode: value, ParentNodes: []Node{assignment, section}}
		}

		if value.continued && position.LineNumber == value.EndPos.LineNumber+1 {
			return FindTokenOutput{CurrentNode: nil, ParentNodes: []Node{assignment, section}}
		}
	}

	return FindTokenOutput{CurrentNode: nil, ParentNodes: []Node{section}}
}

// CommentNode represent the comment nodes in the file.
type CommentNode struct {
	StartPos NodePosition
	EndPos   NodePosition
	Text     *string
}

func (d *CommentNode) String() string {
	strBuilder := strings.Builder{}

	if d.Text != nil {
		if !strings.HasPrefix(*d.Text, "#") && !strings.HasPrefix(*d.Text, ";") {
			strBuilder.WriteString("# ")
		}
		strBuilder.WriteString(*d.Text)
		strBuilder.WriteRune('\n')
	}

	return strBuilder.String()
}

// SectionNode represent the sections, like '[Unit]', in the file.
type SectionNode struct {
	StartPos    NodePosition
	EndPos      NodePosition
	Text        *string
	Assignments []*AssignNode
	Documents   []*CommentNode
}

func (s *SectionNode) String() string {
	strBuilder := strings.Builder{}

	if s.Documents != nil {
		for _, doc := range s.Documents {
			strBuilder.WriteString(doc.String())
		}
	}

	if s.Text != nil {
		if !strings.HasPrefix(*s.Text, "[") {
			strBuilder.WriteString("[")
		}
		strBuilder.WriteString(*s.Text)
		if !strings.HasSuffix(*s.Text, "]") {
			strBuilder.WriteString("]")
		}
		strBuilder.WriteRune('\n')
	}

	for _, assign := range s.Assignments {
		if assign != nil {
			strBuilder.WriteString(assign.String())
		}
	}

	return strBuilder.String()
}

// AssignNode represents a key-value pair like 'Image=foo.image', altogether
// with its document comment.
type AssignNode struct {
	StartPos  NodePosition
	EndPos    NodePosition
	Name      *string
	Value     *ValueNode
	Documents []*CommentNode
}

func (a *AssignNode) String() string {
	strBuilder := strings.Builder{}

	if len(a.Documents) > 0 {
		for _, doc := range a.Documents {
			if doc != nil {
				strBuilder.WriteString(doc.String())
			}
		}
	}

	if a.Name != nil {
		strBuilder.WriteString(*a.Name)
		strBuilder.WriteString("=")
	}
	if a.Value != nil {
		valueText := a.Value.String()
		if len(valueText)+len(*a.Name)+1 <= 80 {
			strBuilder.WriteString(a.Value.String())
		} else {
			// This is a long line, split onto multiple ones by word boundary
			newValueBuilder := strings.Builder{}

			linePos := len(*a.Name) // Keyword itself plus the '=' sign
			for i, r := range []rune(valueText) {
				newValueBuilder.WriteRune(r)
				if i < len(valueText)-2 {
					if linePos > 80 && r == ' ' && []rune(valueText)[i+1] != ' ' {
						// Put a continuation sign, new line and start the next line with 2 character tab
						newValueBuilder.WriteString("\\\n  ")
						linePos = 2
						continue
					}
				}

				linePos++
			}

			strBuilder.WriteString(newValueBuilder.String())
		}
	}
	strBuilder.WriteRune('\n')

	return strBuilder.String()
}

type ValueNode struct {
	StartPos NodePosition
	EndPos   NodePosition
	Value    *string

	continued bool // The value ends with a continuation sign
}

func (v *ValueNode) String() string {
	strBuilder := strings.Builder{}

	if v.Value != nil {
		strBuilder.WriteString(*v.Value)
	}

	return strBuilder.String()
}
