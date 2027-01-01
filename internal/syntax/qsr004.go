package syntax

import (
	"regexp"
	"strings"
)

var qsr004FullyQualifiedImage = regexp.MustCompile(
	`^(?:[a-z0-9]+(?:[a-z0-9._-]+)*\.(?:[a-z0-9]+)|localhost)(?::[0-9]+)?(?:\/[a-z0-9]+(?:[a-zA-Z0-9-._]*))+`,
)

// Check if image name is fully qualified.
var qsr004 = Rule{
	ID:    "qsr004",
	Files: []string{"container", "image", "volume", "artifact"},
	Check: func(c *Context) {
		for _, p := range c.File.All(c.Section, "Image", "Artifact") {
			if strings.HasSuffix(p.Value, ".image") || strings.HasSuffix(p.Value, ".build") {
				continue
			}
			if !qsr004FullyQualifiedImage.MatchString(p.Value) {
				c.Warn(p, "Image name is not fully qualified")
			}
		}
	},
}
