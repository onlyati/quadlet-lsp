package syntax

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQSR001_WithValidSection(t *testing.T) {
	c := struct{ name, text string }{"test.container", "[Container]\nName=app"}

	diags := runRule(t, qsr001, files{c.name: c.text}, c.name, nil)

	require.Len(t, diags, 0)
}

func TestQSR001_WithoutValidSection(t *testing.T) {
	c := struct{ name, text string }{"test.container", "Name=app\nExec=run.sh"}

	diags := runRule(t, qsr001, files{c.name: c.text}, c.name, nil)

	require.Len(t, diags, 1)
	assert.Equal(t, "Missing section from file: Container", diags[0].Message)
}

func TestQSR001_Dropins(t *testing.T) {
	content := files{
		"test.container":           "[Service]\nRestart=no",
		"test.container.d/10.conf": "[Container]\nImage=foo",
	}
	assert.Empty(t, runRule(t, qsr001, content, "test.container", nil))

	// The drop-in does not need the section
	content = files{
		"test.container":           "[Container]\nImage=foo",
		"test.container.d/10.conf": "[Service]\nRestart=no",
	}
	assert.Empty(t, runRule(t, qsr001, content, "test.container.d/10.conf", nil))
}
