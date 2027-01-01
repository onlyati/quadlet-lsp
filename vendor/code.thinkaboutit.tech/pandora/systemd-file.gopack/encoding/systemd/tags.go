package systemd

import (
	"reflect"
	"strings"
)

type structTagOptions struct {
	name      string
	omitempty bool
	ignore    bool
}

// parseTag extracts the field name and options (e.g. `systemd:"Image,omitempty"`)
func parseTag(field reflect.StructField) structTagOptions {
	tag := field.Tag.Get("systemd")
	if tag == "-" {
		return structTagOptions{ignore: true}
	}

	opts := structTagOptions{
		name:      field.Name,
		omitempty: false,
		ignore:    false,
	}

	if tag == "" {
		return opts
	}

	parts := strings.Split(tag, ",")
	if parts[0] != "" {
		opts.name = parts[0]
	}

	for _, opt := range parts[1:] {
		if strings.TrimSpace(opt) == "omitempty" {
			opts.omitempty = true
		}
	}

	return opts
}
