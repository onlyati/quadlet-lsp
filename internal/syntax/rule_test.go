package syntax

import (
	"fmt"
	"testing"

	"github.com/onlyati/quadlet-lsp/internal/testutils"
	"github.com/onlyati/quadlet-lsp/internal/utils"
	"github.com/onlyati/quadlet-lsp/internal/workspace"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// files are the content of a workspace, key is the name of the file.
type files map[string]string

// runRule executes a rule on one file of the workspace.
func runRule(t *testing.T, r Rule, content files, checked string, commander utils.Commander) []protocol.Diagnostic {
	return runRuleWithVersion(t, r, content, checked, commander, utils.BuildPodmanVersion(6, 2, 0))
}

// runRuleWithVersion executes a rule on one file of the workspace with specific Podman version.
func runRuleWithVersion(t *testing.T, r Rule, content files, checked string, commander utils.Commander, version utils.PodmanVersion) []protocol.Diagnostic {
	t.Helper()
	require.Contains(t, content, checked)

	var list []*workspace.File
	for name, text := range content {
		list = append(list, workspace.ParseFile("/quadlets/"+name, text))
	}
	diags := r.run(workspace.New(list...), "/quadlets/"+checked, version, commander)
	for _, d := range diags {
		require.NotNil(t, d.Source)
		assert.Equal(t, "quadlet-lsp."+r.ID, *d.Source)
	}
	return diags
}

func messages(diags []protocol.Diagnostic) []string {
	result := []string{}
	for _, d := range diags {
		result = append(result, d.Message)
	}
	return result
}

// TestRules_Registered tests that every rule is executed exactly once, either
// as old style or as new style.
func TestRules_Registered(t *testing.T) {
	var names []string
	for _, r := range NewSyntaxChecker("", "").checks {
		names = append(names, r.name)
	}
	for _, r := range rules {
		names = append(names, r.ID)
	}

	var expected []string
	for i := 1; i <= 27; i++ {
		expected = append(expected, fmt.Sprintf("qsr%03d", i))
	}
	assert.ElementsMatch(t, expected, names)
}

// TestRule_FindingsBelongToFile tests that a problem is reported only in that
// file which has the property, and it is reported once.
func TestRule_FindingsBelongToFile(t *testing.T) {
	rule := Rule{
		ID:    "qsr999",
		Files: []string{"container"},
		Check: func(c *Context) {
			for _, p := range c.Unit.All(c.Section, "Label") {
				c.Warn(p, "label: %s", p.Value)
			}
		},
	}
	content := files{
		"a.container":           "[Container]\nLabel=a",
		"b.container":           "[Container]\nLabel=b",
		"a.container.d/10.conf": "[Container]\n\nLabel=dropin",
		"container.d/20.conf":   "[Container]\nLabel=common",
		"c.pod":                 "[Pod]\nLabel=pod",
	}

	assert.Equal(t, []string{"label: a"}, messages(runRule(t, rule, content, "a.container", nil)))
	assert.Equal(t, []string{"label: common"}, messages(runRule(t, rule, content, "container.d/20.conf", nil)))
	assert.Empty(t, runRule(t, rule, content, "c.pod", nil))

	diags := runRule(t, rule, content, "a.container.d/10.conf", nil)
	require.Len(t, diags, 1)
	assert.Equal(t, uint32(2), diags[0].Range.Start.Line)
	assert.Equal(t, protocol.DiagnosticSeverityWarning, *diags[0].Severity)
}

// TestRunAll_Disable tests the disabled rules, both on project and file level.
func TestRunAll_Disable(t *testing.T) {
	tmpDir := t.TempDir()
	text := "[Container]\nImage=foo\n"
	testutils.CreateTempFile(t, tmpDir, "foo.container", text)

	run := func(text string, disable ...string) []protocol.Diagnostic {
		return NewSyntaxChecker(text, "file://"+tmpDir+"/foo.container").RunAll(&utils.QuadletConfig{
			WorkspaceRoot: tmpDir,
			Disable:       disable,
			Podman:        utils.BuildPodmanVersion(5, 5, 0),
			Project:       utils.ProjectProperty{DirLevel: utils.AsPtr(2)},
		})
	}

	assert.Equal(t, []string{"Image name is not fully qualified"}, messages(run(text)))
	assert.Empty(t, run(text, "qsr004"))
	assert.Empty(t, run("# disable-qsr: qsr003 qsr004\n"+text))
}
