package syntax

import (
	"testing"

	"github.com/onlyati/quadlet-lsp/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQSR003_ValidProperties(t *testing.T) {
	content := files{
		"foo.container": "[Container]\nContainerName=app\nExec=run.sh\n# Something=comment\nUser=root",
	}
	diags := runRule(t, qsr003, content, "foo.container", nil)
	require.Len(t, diags, 0)
}

func TestQSR003_InvalidProperty(t *testing.T) {
	content := files{
		"foo.container": "[Container]\nContainerName=app\nFoobar=yes\nExec=run.sh",
	}
	diags := runRule(t, qsr003, content, "foo.container", nil)

	require.Len(t, diags, 1)
	assert.Equal(t, "Invalid property is found: Container.Foobar", diags[0].Message)
	assert.Equal(t, uint32(2), diags[0].Range.Start.Line)

	require.NotNil(t, diags[0].Source)
	assert.Equal(t, "quadlet-lsp.qsr003", *diags[0].Source)
}

func TestQSR003_UnknownSection(t *testing.T) {
	content := files{
		"foo.container": "[Test]\nDescription=42",
	}
	diags := runRule(t, qsr003, content, "foo.container", nil)

	require.Len(t, diags, 2)
	require.NotNil(t, diags[0].Source)
	assert.Equal(t, "Invalid section is found: Test", diags[0].Message)

	require.NotNil(t, diags[1].Source)
	assert.Equal(t, "Invalid property is found: Test.Description", diags[1].Message)
	assert.Equal(t, "quadlet-lsp.qsr003", *diags[1].Source)
}

func TestQSR003_XLines(t *testing.T) {
	content := files{
		"foo.container": `
[Container]
Image=docker.io/library/debian:trixie-slim

[X-Maintenance]
When=0 1 * * *
Restart-Pod=allowed
X-Fallback=forbidden
`,
	}
	diags := runRuleWithVersion(t, qsr003, content, "foo.container", nil, utils.BuildPodmanVersion(5, 5, 2))
	require.Len(t, diags, 0)
}

func TestQSR003_OldVersion(t *testing.T) {
	// Memory for container is available from 5.5.0
	content := files{
		"foo.container": "[Container]\nContainerName=app\nMemory=512M",
	}
	diags := runRuleWithVersion(t, qsr003, content, "foo.container", nil, utils.BuildPodmanVersion(5, 2, 0))

	require.Len(t, diags, 1)
	require.NotNil(t, diags[0].Source)
	assert.Equal(t, "quadlet-lsp.qsr003", *diags[0].Source)
	assert.Equal(t, "Invalid property is found: Container.Memory", diags[0].Message)
}

func TestQSR003_UnitAssertProperties(t *testing.T) {
	content := files{
		"foo.container": "[Unit]\nAssertPathExists=/etc/app.conf\nAssertPathIsDirectory=/var/lib/app",
	}
	diags := runRuleWithVersion(t, qsr003, content, "foo.container", nil, utils.BuildPodmanVersion(5, 5, 2))
	require.Len(t, diags, 0)
}
