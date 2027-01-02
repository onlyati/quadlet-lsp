package syntax

import (
	"strings"

	"github.com/onlyati/quadlet-lsp/internal/data"
	"github.com/onlyati/quadlet-lsp/internal/workspace"
)

// Checking for invalid properties
var qsr003 = Rule{
	ID:    "qsr003",
	Files: workspace.Types,
	Check: func(c *Context) {
		for _, s := range c.File.Sections {
			if s.Name == "Service" {
				// The [Service] section is not yet implemented
				continue
			}
			if strings.HasPrefix(s.Name, "X-") {
				continue
			}

			_, found := data.PropertiesMap[s.Name]
			if !found {
				c.ErrorOnSection(s, "Invalid section is found: %s", s.Name)
				continue
			}
		}

		for _, p := range c.File.Properties {
			if p.Section == "Service" {
				// The [Service] section is not yet implemented
				continue
			}

			if strings.HasPrefix(p.Section, "X-") || strings.HasPrefix(p.Name, "X-") {
				// The X- is ignored by systemd, can be used by other tools
				continue
			}

			validProps, found := data.PropertiesMap[p.Section]
			if !found {
				c.Error(p, "Invalid property is found: %s.%s", p.Section, p.Name)
				continue
			}

			found = false
			for _, prop := range validProps {
				if prop.Label == p.Name && c.Podman.GreaterOrEqual(prop.MinVersion) {
					found = true
					break
				}
			}
			if !found {
				c.Error(p, "Invalid property is found: %s.%s", p.Section, p.Name)
			}

		}
	},
}
