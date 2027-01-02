package syntax

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQSR026_ValidBase(t *testing.T) {
	content := files{
		"foo.artifact": "[Artifact]\nArtifact=foo.io/bar/example:latest",
	}

	diags := runRule(t, qsr026, content, "foo.artifact", nil)
	require.Len(t, diags, 0)
}

func TestQSR026_ValidDropins(t *testing.T) {
	content := files{
		"foo.artifact.d/artifact.conf": "[Artifact]\nArtifact=foo.io/bar/example2:latest",
		"foo.artifact":                 "[Artifact]\nAuthFile=/etc/registry/auth.json",
	}

	diags := runRule(t, qsr026, content, "foo.artifact", nil)
	require.Len(t, diags, 0)
}

func TestQSR026_Invalid(t *testing.T) {
	content := files{
		"foo.artifact.d/volume.conf": "[Artifact]\nTLSVerify=false",
		"foo.artifact":               "[Artifact]\nAuthFile=/etc/registry/auth.json",
	}

	diags := runRule(t, qsr026, content, "foo.artifact", nil)
	require.Len(t, diags, 1)
	assert.Equal(t, "Artifact Quadlet file does not have Artifact property", diags[0].Message)
}

func TestQSR026_DropinWithoutQuadlet(t *testing.T) {
	content := files{
		"foo.artifact.d/volume.conf": "[Artifact]\nTLSVerify=false",
	}

	diags := runRule(t, qsr026, content, "foo.artifact.d/volume.conf", nil)
	assert.Len(t, diags, 0)
}
