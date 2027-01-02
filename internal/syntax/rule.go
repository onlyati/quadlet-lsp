package syntax

import (
	"fmt"
	"slices"

	"github.com/onlyati/quadlet-lsp/internal/utils"
	"github.com/onlyati/quadlet-lsp/internal/workspace"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// Rule is the definition of a syntax rule. To add a new one, define it in its
// own file and put it into the 'rules' list.
//
//	var qsr018 = Rule{
//		ID:    "qsr018",
//		Files: []string{"container"},
//		Check: func(c *Context) {
//			for _, p := range c.Unit.All(c.Section, "PublishPort") {
//				c.Error(p, "Something is wrong with: %s", p.Value)
//			}
//		},
//	}
type Rule struct {
	ID    string         // For example: qsr001
	Files []string       // Quadlet types where the rule is applied, their drop-ins are included
	Check func(*Context) // Report the problems via Context
}

// Context is everything that a rule can use. The parsed content is shared
// between rules, they must not change it.
type Context struct {
	File      *workspace.File      // The file that is checked, it can be a drop-in
	Unit      *workspace.Unit      // The Quadlet that the file belongs to, merged with its drop-ins
	Workspace *workspace.Workspace // All other Quadlets
	Section   string               // Expected main section, based on the file name, for example: Container
	Podman    utils.PodmanVersion
	Commander utils.Commander

	ruleID   string
	findings []finding
}

type finding struct {
	path       string
	diagnostic protocol.Diagnostic
}

// Error reports an error on the whole property.
func (c *Context) Error(p workspace.Property, format string, args ...any) {
	c.report(p.Path, p.Range, protocol.DiagnosticSeverityError, format, args...)
}

// Warn reports a warning on the whole property.
func (c *Context) Warn(p workspace.Property, format string, args ...any) {
	c.report(p.Path, p.Range, protocol.DiagnosticSeverityWarning, format, args...)
}

// Info reports an information on the whole property.
func (c *Context) Info(p workspace.Property, format string, args ...any) {
	c.report(p.Path, p.Range, protocol.DiagnosticSeverityInformation, format, args...)
}

// ErrorAt reports an error on a part of the property, see Property.PartRange.
func (c *Context) ErrorAt(p workspace.Property, at protocol.Range, format string, args ...any) {
	c.report(p.Path, at, protocol.DiagnosticSeverityError, format, args...)
}

// ErrorOnQuadlet reports an error at the beginning of the Quadlet file. Use this
// when something is missing, so there is no property to report on.
func (c *Context) ErrorOnQuadlet(format string, args ...any) {
	c.report(c.Unit.Files[0].Path, protocol.Range{}, protocol.DiagnosticSeverityError, format, args...)
}

// ErrorOnSection reports an error on the section header.
func (c *Context) ErrorOnSection(s workspace.Section, format string, args ...any) {
	c.report(s.Path, s.Range, protocol.DiagnosticSeverityError, format, args...)
}

func (c *Context) report(path string, at protocol.Range, severity protocol.DiagnosticSeverity, format string, args ...any) {
	c.findings = append(c.findings, finding{
		path: path,
		diagnostic: protocol.Diagnostic{
			Range:    at,
			Severity: &severity,
			Source:   new("quadlet-lsp." + c.ruleID),
			Message:  fmt.Sprintf(format, args...),
		},
	})
}

// run executes the rule on a file. Only those problems are returned that are in
// this file, the ones in other files are reported when those are checked.
func (r Rule) run(w *workspace.Workspace, path string, podman utils.PodmanVersion, commander utils.Commander) []protocol.Diagnostic {
	file := w.File(path)
	if file == nil || !slices.Contains(r.Files, workspace.TypeOf(file.Path)) {
		return nil
	}

	var diags []protocol.Diagnostic
	for _, unit := range w.UnitsOf(file.Path) {
		c := Context{
			File:      file,
			Unit:      unit,
			Workspace: w,
			Section:   unit.Section,
			Podman:    podman,
			Commander: commander,
			ruleID:    r.ID,
		}
		r.Check(&c)

		for _, f := range c.findings {
			// A drop-in can belong to more Quadlets, same problem is enough once
			known := slices.ContainsFunc(diags, func(d protocol.Diagnostic) bool {
				return d.Range == f.diagnostic.Range && d.Message == f.diagnostic.Message
			})
			if f.path == file.Path && !known {
				diags = append(diags, f.diagnostic)
			}
		}
	}
	return diags
}
