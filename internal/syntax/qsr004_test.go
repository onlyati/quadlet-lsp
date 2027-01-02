package syntax

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQSR004_Valid(t *testing.T) {
	cases := []struct{ name, text string }{
		{"test1.container", "[Container]\nImage=docker.io/library/debian:bookworm-slim"},
		{"test2.container", "[Container]\nImage=ghcr.io/henrygd/beszel/beszel-agent:latest"},
		{"test3.container", "[Container]\nImage=localhost/test"},
		{"test3.container", "[Container]\nImage=localhost:5000/test"},
		{"test3.container", "[Container]\nImage=example.com:5000/test"},
		{"test3.artifact", "[Artifact]\nArtifact=example.com:5000/test"},
		{"test.image", "[Image]\nImage=docker.io/library/debian:bookworm-slim"},
		{"test.container", "[Container]\nImage=db.image"},
		{"test.container", "[Container]\nImage=db.build"},
		{"test.pod", "[Pod]\nImage=library/debian:bookworm-slim"}, // Not checked in pod
		// Value starts in a new line (#196)
		{"test.container", "[Container]\nImage= \\\n  docker.io/library/debian:bookworm-slim"},
	}

	for _, c := range cases {
		assert.Empty(t, runRule(t, qsr004, files{c.name: c.text}, c.name, nil), c.text)
	}
}

func TestQSR004_Invalid(t *testing.T) {
	cases := []struct{ name, text string }{
		{"test1.container", "[Container]\nImage=library/debian:bookworm-slim"},
		{"test1.container", "[Container]\nImage=localhost"},
		{"test1.container", "[Container]\nImage=localhost/"},
		{"test1.artifact", "[Artifact]\nArtifact=localhost/"},
		{"test.image", "[Image]\nImage=library/debian:bookworm-slim"},
	}

	for _, c := range cases {
		diags := runRule(t, qsr004, files{c.name: c.text}, c.name, nil)
		require.Equal(t, []string{"Image name is not fully qualified"}, messages(diags), c.text)
	}
}
