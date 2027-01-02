package syntax

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQSR025_ValidBase(t *testing.T) {
	c := struct{ name, text string }{
		"foo.container", "[Container]\nImage=foo.image",
	}

	diags := runRule(t, qsr025, files{c.name: c.text}, c.name, nil)
	require.Len(t, diags, 0)
}

func TestQSR025_ValidDropins(t *testing.T) {
	content := files{
		"foo.container":              "[Container]\nLabel=app=foo",
		"foo.container.d/image.conf": "[Container]\nImage=foo.image",
	}

	diags := runRule(t, qsr025, content, "foo.container", nil)
	require.Len(t, diags, 0)
}

func TestQSR025_ValidNestedDropins(t *testing.T) {
	content := files{
		"foo-app/foo.container":              "[Container]\nLabel=app=foo",
		"foo-app/foo.container.d/image.conf": "[Container]\nImage=foo.image",
	}

	diags := runRule(t, qsr025, content, "foo-app/foo.container", nil)
	require.Len(t, diags, 0)
}

func TestQSR025_Invalid(t *testing.T) {
	content := files{
		"foo.container":               "[Container]\nLabel=app=foo",
		"foo.container.d/volume.conf": "[Container]\nVolume=foo.volume:/app",
	}

	diags := runRule(t, qsr025, content, "foo.container", nil)
	require.Len(t, diags, 1)
	assert.Equal(t, "Container Quadlet file does not have Image property", diags[0].Message)
}

func TestQSR025_DropinWithoutQuadlet(t *testing.T) {
	content := files{"foo.container.d/volume.conf": "[Container]\nVolume=foo.volume:/app"}

	diags := runRule(t, qsr025, content, "foo.container.d/volume.conf", nil)
	assert.Len(t, diags, 0)
}
