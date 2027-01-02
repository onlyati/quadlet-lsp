package syntax

import (
	"path/filepath"
)

var qsr001 = Rule{
	ID:    "qsr001",
	Files: []string{"image", "container", "volume", "network", "kube", "pod", "build", "artifact"},
	Check: func(c *Context) {
		if filepath.Ext(c.File.Path) == ".conf" {
			return // Drop-ins do not need the section
		}

		if !c.Unit.HasSection(c.Section) {
			c.ErrorOnQuadlet("Missing section from file: %s", c.Section)
		}
	},
}
