package syntax

import (
	"github.com/onlyati/quadlet-lsp/internal/workspace"
)

// Container cannot have Network if belongs to a pod
var qsr019 = Rule{
	ID:    "qsr019",
	Files: []string{workspace.QuadletTypeContainer},
	Check: func(c *Context) {
		pod, found := c.Unit.Last(c.Section, "Pod")
		if !found {
			return
		}
		for _, p := range c.Unit.All(c.Section, "Network") {
			c.Error(
				p,
				"Container cannot have Network because belongs to a pod: %s",
				pod.Value,
			)
		}
	},
}
