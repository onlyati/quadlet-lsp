package syntax

import (
	"path/filepath"

	"github.com/onlyati/quadlet-lsp/internal/workspace"
)

// Verify if image is present in container Quadlets
var qsr025 = Rule{
	ID:    "qsr025",
	Files: []string{workspace.QuadletTypeContainer},
	Check: func(c *Context) {
		if filepath.Ext(c.File.Path) == ".conf" {
			return // Only the Quadlet is checked, not its drop-ins
		}

		hasImage := false
		for range c.Unit.All(c.Section, "Image") {
			hasImage = true
		}

		if !hasImage {
			c.ErrorOnQuadlet("Container Quadlet file does not have Image property")
		}
	},
}
