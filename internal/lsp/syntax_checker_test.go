package lsp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/onlyati/quadlet-lsp/internal/documents"
	"github.com/onlyati/quadlet-lsp/internal/testutils"
	"github.com/onlyati/quadlet-lsp/internal/utils"
	"github.com/onlyati/quadlet-lsp/internal/workspace"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// TestWorkspaceChecker_Related tests that a change is visible in the files that
// refer to the changed one.
func TestWorkspaceChecker_Related(t *testing.T) {
	root := t.TempDir()
	volume := testutils.CreateTempFile(t, root, "data@.volume", "[Volume]\n")
	cfg := &utils.QuadletConfig{
		WorkspaceRoot: root,
		Podman:        utils.BuildPodmanVersion(5, 5, 0),
		Project:       utils.ProjectProperty{DirLevel: utils.AsPtr(2)},
	}

	docs := documents.NewDocuments()
	appURI := "file://" + root + "/app%40.container" // VS Code encodes the '@'
	docs.Add(appURI, "[Container]\nImage=docker.io/library/a:1\nVolume=data@%i.volume:/data\n")
	docs.Add("file://"+root+"/other.network", "[Network]\n")

	c := workspaceChecker{loader: workspace.NewLoader()}
	check := func(changed string) map[string][]string {
		published := map[string][]string{}
		c.check(&docs, cfg, func(p protocol.PublishDiagnosticsParams) {
			require.NotNil(t, p.Diagnostics, "nil does not clear the earlier problems")
			published[p.URI] = []string{}
			for _, d := range p.Diagnostics {
				published[p.URI] = append(published[p.URI], d.Message)
			}
		}, func(current, previous *workspace.Workspace) []string {
			return append(append(current.Related(changed), previous.Related(changed)...), changed)
		})
		return published
	}

	assert.Equal(t, map[string][]string{appURI: {}}, check(volume))

	require.NoError(t, os.Remove(volume))
	assert.Equal(t, map[string][]string{appURI: {"Volume file does not exists: data@.volume"}}, check(volume))

	// A new file that is not saved yet also solves it
	docs.Add("file://"+volume, "[Volume]\n")
	assert.Empty(t, check(volume)[appURI])
}

// TestWatchWorkspace tests that changes outside of the editor are noticed.
func TestWatchWorkspace(t *testing.T) {
	root := t.TempDir()
	testutils.CreateTempFile(t, root, "foo.container", "[Container]\n")
	testutils.CreateTempFile(t, root, "README.md", "text")

	watcher, err := fsnotify.NewWatcher()
	require.NoError(t, err)
	defer func() { _ = watcher.Close() }()

	events := make(chan string, 100)
	go watchWorkspace(watcher, root, 2,
		func(path string) { events <- strings.TrimPrefix(path, root+"/") },
		func() { events <- "directory" },
	)
	expect := func(expected string) {
		t.Helper()
		timeout := time.After(5 * time.Second)
		for {
			select {
			case got := <-events:
				if got == expected {
					return
				}
				require.NotEqual(t, "README.md", got)
			case <-timeout:
				require.Fail(t, "no event for "+expected)
			}
		}
	}
	require.Eventually(t, func() bool { return len(watcher.WatchList()) == 1 }, 5*time.Second, 5*time.Millisecond)

	require.NoError(t, os.WriteFile(filepath.Join(root, "README.md"), []byte("new"), 0o644))
	require.NoError(t, os.Remove(filepath.Join(root, "foo.container")))
	expect("foo.container")

	testutils.CreateTempDir(t, root, "foo.container.d")
	expect("directory")
	testutils.CreateTempFile(t, filepath.Join(root, "foo.container.d"), "10.conf", "[Container]\n")
	expect("foo.container.d/10.conf")

	require.NoError(t, os.Rename(filepath.Join(root, "foo.container.d"), filepath.Join(root, "bar.container.d")))
	expect("directory")
}
