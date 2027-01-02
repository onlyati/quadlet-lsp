package syntax

import (
	"path/filepath"

	"github.com/onlyati/quadlet-lsp/internal/workspace"
)

// Verify if artifact is present in Artifact Quadlets
var qsr026 = Rule{
	ID:    "qsr026",
	Files: []string{workspace.QuadletTypeArtifact},
	Check: func(c *Context) {
		if filepath.Ext(c.File.Path) == ".conf" {
			return // Only the Quadlet is checked, not its drop-ins
		}

		hasArtifact := false
		for range c.Unit.All(c.Section, "Artifact") {
			hasArtifact = true
		}

		if !hasArtifact {
			c.ErrorOnQuadlet("Artifact Quadlet file does not have Artifact property")
		}
	},
}
