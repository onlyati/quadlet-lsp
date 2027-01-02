package syntax

import (
	"github.com/onlyati/quadlet-lsp/internal/workspace"
)

// Some property can have empty value. Their purpose is to reset
// the previous value.
var qsr002Resettable = map[string]struct{}{
	"AddCapability":        {},
	"AddDevice":            {},
	"AddHost":              {},
	"Annotation":           {},
	"BuildArg":             {},
	"ConfigMap":            {},
	"ContainersConfModule": {},
	"DNS":                  {},
	"DNSOption":            {},
	"DNSSearch":            {},
	"DropCapability":       {},
	"Entrypoint":           {},
	"Environment":          {},
	"EnvironmentFile":      {},
	"ExposeHostPort":       {},
	"Gateway":              {},
	"GIDMap":               {},
	"GlobalArgs":           {},
	"GroupAdd":             {},
	"ImageTag":             {},
	"IPRange":              {},
	"Label":                {},
	"LogOpt":               {},
	"Mask":                 {},
	"Mount":                {},
	"Network":              {},
	"NetworkAlias":         {},
	"PodmanArgs":           {},
	"PublishPort":          {},
	"RemapGid":             {},
	"RemapUid":             {},
	"Secret":               {},
	"Subnet":               {},
	"Sysctl":               {},
	"Tmpfs":                {},
	"UIDMap":               {},
	"Ulimit":               {},
	"Unmask":               {},
	"Volume":               {},
	"Yaml":                 {},

	"Kube.AutoUpdate": {},
	"Network.Options": {},
	"Pod.HostName":    {},
}

// Checking for unfinihsed lines
var qsr002 = Rule{
	ID:    "qsr002",
	Files: workspace.Types,
	Check: func(c *Context) {
		for _, p := range c.File.Properties {
			if p.Value != "" {
				continue
			}

			_, resettable := qsr002Resettable[p.Name]
			_, resettableInSection := qsr002Resettable[p.Section+"."+p.Name]
			if !resettable && !resettableInSection {
				c.Error(p, "Line is unfinished")
			}
		}
	},
}
