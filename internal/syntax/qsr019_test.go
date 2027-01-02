package syntax

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQSR019_Valid(t *testing.T) {
	content := files{
		"test1.container": "[Container]\nPod=test.pod",
	}

	diags := runRule(t, qsr019, content, "test1.container", nil)
	require.Len(t, diags, 0)
}

func TestQSR019_Invalid(t *testing.T) {
	cases := []struct {
		name    string
		content files
		checked string
		pod     string
	}{
		{
			name: "same file",
			content: files{
				"test1.container": "[Container]\nPod=test.pod\nNetwork=my.network",
			},
			checked: "test1.container",
			pod:     "test.pod",
		},
		{
			name: "pod is in drop-in",
			content: files{
				"test1.container":               "[Container]\nNetwork=my.network",
				"test1.container.d/10-pod.conf": "[Container]\nPod=foo.pod",
			},
			checked: "test1.container",
			pod:     "foo.pod",
		},
		{
			name: "pod is in less specific drop-in",
			content: files{
				"foo-bar-baz.container":                   "[Container]\nNetwork=foo.network\nImage=foo.image",
				"foo-bar-baz.container.d/10-network.conf": "[Container]\nPublishPort=8080:8080",
				"foo-bar-.container.d/10-pod.conf":        "[Container]\nPod=foo.pod",
			},
			checked: "foo-bar-baz.container",
			pod:     "foo.pod",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			diags := runRule(t, qsr019, c.content, c.checked, nil)
			require.Equal(t, []string{
				"Container cannot have Network because belongs to a pod: " + c.pod,
			}, messages(diags))
		})
	}
}

func TestQSR019_PortInDropin(t *testing.T) {
	content := files{
		"foo.container":           "[Container]\nPod=foo.pod",
		"foo.container.d/10.conf": "[Container]\n\n\nNetwork=foo.network",
	}

	assert.Empty(t, runRule(t, qsr019, content, "foo.container", nil))

	diags := runRule(t, qsr019, content, "foo.container.d/10.conf", nil)
	require.Len(t, diags, 1)
	assert.Equal(t, uint32(3), diags[0].Range.Start.Line)
}
