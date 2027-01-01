package syntax

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQSR018_Valid(t *testing.T) {
	content := files{"test1.container": "[Container]\nPod=test.pod"}
	assert.Empty(t, runRule(t, qsr018, content, "test1.container", nil))
}

func TestQSR018_Invalid(t *testing.T) {
	cases := []struct {
		name    string
		content files
		checked string
		pod     string
	}{
		{
			name:    "same file",
			content: files{"test1.container": "[Container]\nPod=test.pod\nPublishPort=420:69"},
			checked: "test1.container",
			pod:     "test.pod",
		},
		{
			name: "pod is in drop-in",
			content: files{
				"foo.container":               "[Container]\nImage=foo.image\nPublishPort=8080:8080",
				"foo.container.d/10-pod.conf": "[Container]\nPod=foo.pod",
			},
			checked: "foo.container",
			pod:     "foo.pod",
		},
		{
			name: "pod is in less specific drop-in",
			content: files{
				"foo-bar-baz.container":                   "[Container]\nImage=foo.image\nPublishPort=8080:8080",
				"foo-bar-baz.container.d/10-network.conf": "[Container]\nNetwork=foo.network",
				"foo-bar-.container.d/10-pod.conf":        "[Container]\nPod=foo.pod",
			},
			checked: "foo-bar-baz.container",
			pod:     "foo.pod",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			diags := runRule(t, qsr018, c.content, c.checked, nil)
			require.Equal(t, []string{
				"Container cannot have PublishPort because belongs to a pod: " + c.pod,
			}, messages(diags))
		})
	}
}

// TestQSR018_PortInDropin tests that the problem is reported in the drop-in
// file when the port is published from there.
func TestQSR018_PortInDropin(t *testing.T) {
	content := files{
		"foo.container":           "[Container]\nPod=foo.pod",
		"foo.container.d/10.conf": "[Container]\n\n\nPublishPort=80:80",
	}

	assert.Empty(t, runRule(t, qsr018, content, "foo.container", nil))

	diags := runRule(t, qsr018, content, "foo.container.d/10.conf", nil)
	require.Len(t, diags, 1)
	assert.Equal(t, uint32(3), diags[0].Range.Start.Line)
}
