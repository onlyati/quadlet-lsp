package cli

import (
	"os"
	"path"
	"testing"

	"github.com/onlyati/quadlet-lsp/internal/testutils"
	"github.com/onlyati/quadlet-lsp/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestRunCLI(t *testing.T) {
	tmpDir := t.TempDir()
	_ = os.Chdir(tmpDir)

	testutils.CreateTempFile(t, tmpDir, ".quadletrc.json", `{ "podmanVersion": "5.5.0" }`)
	testutils.CreateTempFile(t, tmpDir, "foo.container", "[Container]\nImage=foo")
	testutils.CreateTempDir(t, tmpDir, "foo.container.d")
	testutils.CreateTempFile(t, path.Join(tmpDir, "foo.container.d"), "label.conf", "[Container]\nLabel=Test")

	args := [][]string{
		{},
		{"."},
		{tmpDir},
	}
	for _, arg := range args {
		output, err := runCheckCLI(arg, utils.CommandExecutor{})

		assert.Equal(t, 3, len(output))
		assert.ErrorIs(t, err, ErrProblemsFound)
	}
}

// The specified directory must be checked, not the current working directory.
func TestExecuteCheckUsesDirectoryParameter(t *testing.T) {
	cleanDir := t.TempDir()
	badDir := t.TempDir()
	testutils.CreateTempFile(t, cleanDir, ".quadletrc.json", `{ "podmanVersion": "5.5.0" }`)
	testutils.CreateTempFile(t, badDir, ".quadletrc.json", `{ "podmanVersion": "5.5.0" }`)
	testutils.CreateTempFile(t, badDir, "foo.container", "[Container]\nImage=foo")

	t.Chdir(cleanDir)
	assert.ErrorIs(t, CliCommand{Command: "check", Parms: []string{badDir}}.Execute(), ErrProblemsFound)
	assert.NoError(t, CliCommand{Command: "check"}.Execute())

	t.Chdir(badDir)
	assert.NoError(t, CliCommand{Command: "check", Parms: []string{cleanDir}}.Execute())

	err := CliCommand{Command: "check", Parms: []string{path.Join(badDir, "missing")}}.Execute()
	assert.ErrorIs(t, err, os.ErrNotExist)
}

// Other Quadlets and drop-ins must be found in the specified directory, even if
// the command is executed from somewhere else.
func TestCheckFindsReferencesInDirectory(t *testing.T) {
	workDir := t.TempDir()
	testutils.CreateTempFile(t, workDir, ".quadletrc.json", `{ "podmanVersion": "5.5.0", "disable": ["qsr011", "qsr020"] }`)
	t.Chdir(workDir)

	dir := t.TempDir()
	testutils.CreateTempFile(t, dir, "data.volume", "[Volume]\n")
	testutils.CreateTempFile(t, dir, "web.pod", "[Pod]\n")
	testutils.CreateTempFile(t, dir, "foo.container", "[Container]\nImage=docker.io/library/a:1\nVolume=data.volume:/data\nPod=web.pod\n")

	output, err := runCheckCLI([]string{dir}, utils.CommandExecutor{})
	assert.NoError(t, err)
	assert.Len(t, output, 1)

	testutils.CreateTempDir(t, dir, "foo.container.d")
	testutils.CreateTempFile(t, path.Join(dir, "foo.container.d"), "10.conf", "[Container]\n\nPublishPort=80:80\n")
	output, err = runCheckCLI([]string{dir}, utils.CommandExecutor{})
	assert.ErrorIs(t, err, ErrProblemsFound)
	assert.Len(t, output, 2)
	assert.Contains(t, output[1], "foo.container.d/10.conf ")
	assert.Contains(t, output[1], "qsr018, 02.000-02.017")
}
