package syntax

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQSR002_UnfinishedLine(t *testing.T) {
	content := files{
		"foo.container": "[Container]\nName=\nExec=run.sh",
	}
	diags := runRule(t, qsr002, content, "foo.container", nil)

	require.Len(t, diags, 1)
	assert.Equal(t, "Line is unfinished", diags[0].Message)
	assert.NotEqual(t, 0, diags[0].Range.Start.Line)

	require.NotNil(t, diags[0].Source)
	assert.Equal(t, "quadlet-lsp.qsr002", *diags[0].Source)
}

func TestQSR002_CompleteLinesOnly(t *testing.T) {
	content := files{
		"foo.container": "[Container]\nName=web\nExec=run.sh",
	}
	diags := runRule(t, qsr002, content, "foo.container", nil)
	require.Len(t, diags, 0)
}

func TestQSR002_Environment(t *testing.T) {
	content := files{
		"foo.container": "[Container]\nEnvironment=FOO=bar\nEnvironment=",
	}
	diags := runRule(t, qsr002, content, "foo.container", nil)
	require.Len(t, diags, 0)
}
