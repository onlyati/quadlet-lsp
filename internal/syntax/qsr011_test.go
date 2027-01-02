package syntax

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

type mockCommanderQSR011 struct{}

func (m mockCommanderQSR011) Run(name string, args ...string) ([]string, error) {
	if args[2] == "mock1" {
		return []string{
			`[`,
			`	{`,
			`		 "Config": {`,
			`			"ExposedPorts": {`,
			`				"8080/tcp": {}`,
			`			}`,
			`		 }`,
			`	}`,
			`]`,
		}, nil
	}
	if args[2] == "mock2" {
		return []string{
			`[`,
			`	{`,
			`		 "Config": {`,
			`			"ExposedPorts": {`,
			`				"69/tcp": {}`,
			`			}`,
			`		 }`,
			`	}`,
			`]`,
		}, nil
	}
	if args[2] == "mock3" {
		return []string{
			`[`,
			`	{`,
			`		 "Config": {`,
			`			"ExposedPorts": {`,
			`				"8080/tcp": {},`,
			`				"8081/tcp": {},`,
			`				"8082/tcp": {},`,
			`				"8083/tcp": {}`,
			`			}`,
			`		 }`,
			`	}`,
			`]`,
		}, nil
	}

	return []string{}, errors.New("invalid image")
}

func TestQSR011_Valid(t *testing.T) {
	cases := []struct {
		name    string
		content files
		checked string
	}{
		{
			name:    "container",
			content: files{"test1.container": "[Container]\nImage=mock1\nPublishPort=42069:8080"},
			checked: "test1.container",
		},
		{
			name:    "protocol is specified",
			content: files{"test1.container": "[Container]\nImage=mock1\nPublishPort=42069:8080/tcp"},
			checked: "test1.container",
		},
		{
			name:    "port range",
			content: files{"test1.container": "[Container]\nImage=mock3\nPublishPort=42080-42083:8080-8083"},
			checked: "test1.container",
		},
		{
			name: "pod",
			content: files{
				"test.pod":        "[Pod]\nPublishPort=42069:8080",
				"test1.container": "[Container]\nPod=test.pod\nImage=mock1",
				"test2.container": "[Container]\nPod=test.pod\nImage=mock2",
			},
			checked: "test.pod",
		},
		{
			name: "pod, where image is in drop-in",
			content: files{
				"foo.pod":                         "[Pod]\nPublishPort=10080:8080",
				"foo-bar-baz.container":           "[Container]\nPod=foo.pod",
				"foo-bar-.container.d/image.conf": "[Container]\nImage=mock1",
			},
			checked: "foo.pod",
		},
		{
			name: "image Quadlet",
			content: files{
				"foo.container": "[Container]\nImage=foo.image\nPublishPort=10080:8080",
				"foo.image":     "[Image]\nImage=mock1",
			},
			checked: "foo.container",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Empty(t, runRule(t, qsr011, c.content, c.checked, mockCommanderQSR011{}))
		})
	}
}

func TestQSR011_Invalid(t *testing.T) {
	cases := []struct {
		name     string
		content  files
		checked  string
		expected string
	}{
		{
			name:     "container",
			content:  files{"test1.container": "[Container]\nImage=mock1\nPublishPort=42069:8081"},
			checked:  "test1.container",
			expected: "Port (8081) is not exposed in the image, exposed ports: [8080]",
		},
		{
			name: "pod",
			content: files{
				"test.pod":        "[Pod]\nPublishPort=42069:5432",
				"test1.container": "[Container]\nPod=test.pod\nImage=mock1",
				"test2.container": "[Container]\nPod=test.pod\nImage=mock2",
			},
			checked:  "test.pod",
			expected: "Port (5432) is not exposed in the image, exposed ports: [8080 69]",
		},
		{
			name: "image is in drop-in",
			content: files{
				"foo.container":              "[Container]\nPublishPort=420:69",
				"foo.container.d/image.conf": "[Container]\nImage=mock1",
			},
			checked:  "foo.container",
			expected: "Port (69) is not exposed in the image, exposed ports: [8080]",
		},
		{
			name: "both are in drop-ins",
			content: files{
				"foo-bar-baz.container":             "[Container]",
				"foo-bar-baz.container.d/port.conf": "[Container]\nPublishPort=8080:8080",
				"foo-bar-.container.d/image.conf":   "[Container]\nImage=mock2",
			},
			checked:  "foo-bar-baz.container.d/port.conf",
			expected: "Port (8080) is not exposed in the image, exposed ports: [69]",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			diags := runRule(t, qsr011, c.content, c.checked, mockCommanderQSR011{})
			require.Equal(t, []string{c.expected}, messages(diags))
			assert.Equal(t, protocol.DiagnosticSeverityError, *diags[0].Severity)
		})
	}
}

// TestQSR011_NotVerified tests the cases when the ports cannot be checked.
func TestQSR011_NotVerified(t *testing.T) {
	cases := []struct{ name, text, expected string }{
		{
			"missing image",
			"[Container]\nImage=mock0\nPublishPort=42069:8080",
			"Not able to verify exposed ports, because image not pulled: [mock0]",
		},
		{
			"invalid start range",
			"[Container]\nImage=mock3\nPublishPort=42080-42083:hello-8083",
			"Not able to verify exposed ports, because start port is not a number: hello",
		},
		{
			"invalid end range",
			"[Container]\nImage=mock3\nPublishPort=42080-42083:8080-world",
			"Not able to verify exposed ports, because end port is not a number: world",
		},
		{
			"invalid range",
			"[Container]\nImage=mock3\nPublishPort=42080-42083:8080-",
			"Not able to verify exposed ports, because end port is not a number: ",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			diags := runRule(t, qsr011, files{"test1.container": c.text}, "test1.container", mockCommanderQSR011{})
			require.Equal(t, []string{c.expected}, messages(diags))
			assert.Equal(t, protocol.DiagnosticSeverityInformation, *diags[0].Severity)
		})
	}
}
