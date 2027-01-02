package syntax

import "github.com/onlyati/quadlet-lsp/internal/workspace"

// Container cannot have PublishPort if belongs to a pod
var qsr018 = Rule{
	ID:    "qsr018",
	Files: []string{workspace.QuadletTypeContainer},
	Check: func(c *Context) {
		pod, found := c.Unit.Last(c.Section, "Pod")
		if !found {
			return
		}
		for _, p := range c.Unit.All(c.Section, "PublishPort") {
			c.Error(p, "Container cannot have PublishPort because belongs to a pod: %s", pod.Value)
		}
	},
}
