package syntax

import (
	"path/filepath"

	"github.com/onlyati/quadlet-lsp/internal/workspace"
)

var qsr001 = Rule{
	ID:    "qsr001",
	Files: workspace.Types,
	Check: func(c *Context) {
		if filepath.Ext(c.File.Path) == ".conf" {
			return // Drop-ins do not need the section
		}

		if !c.Unit.HasSection(c.Section) {
			c.ErrorOnQuadlet("Missing section from file: %s", c.Section)
		}
	},
}
