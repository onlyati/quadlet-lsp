package syntax

import (
	"strings"

	"github.com/onlyati/quadlet-lsp/internal/utils"
)

// Volume file does not exists
var qsr013 = Rule{
	ID:    "qsr013",
	Files: []string{"container", "pod", "build"},
	Check: func(c *Context) {
		for _, p := range c.File.All(c.Section, "Volume") {
			volume, _, _ := strings.Cut(p.Value, ":")
			if !strings.HasSuffix(volume, ".volume") {
				continue
			}
			if _, found := c.Workspace.Find(volume); found {
				continue
			}

			name := volume
			if strings.Contains(volume, "@") {
				name = utils.ConvertTemplateNameToFile(volume)
			}
			c.ErrorAt(p, p.PartRange(volume), "Volume file does not exists: %s", name)
		}
	},
}
