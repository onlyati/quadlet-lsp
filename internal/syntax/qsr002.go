package syntax

import (
	"github.com/onlyati/quadlet-lsp/internal/workspace"
)

// Checking for unfinihsed lines
var qsr002 = Rule{
	ID:    "qsr002",
	Files: workspace.Types,
	Check: func(c *Context) {
		for _, p := range c.File.Properties {
			if p.Name == "Environment" {
				// For Environment, it is allowed to have empty value to clear previous value
				continue
			}
			if p.Value == "" {
				c.Error(p, "Line is unfinished")
			}
		}
	},
}
