package workspace

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"code.thinkaboutit.tech/pandora/systemd-file.gopack/encoding/systemd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func create(files map[string]string) *Workspace {
	var list []*File
	for path, text := range files {
		list = append(list, ParseFile(path, text))
	}
	return New(list...)
}

func values(properties []Property) []string {
	var result []string
	for _, p := range properties {
		result = append(result, p.Value)
	}
	return result
}

func textRange(startLine, startChar, endLine, endChar uint32) protocol.Range {
	return protocol.Range{
		Start: protocol.Position{Line: startLine, Character: startChar},
		End:   protocol.Position{Line: endLine, Character: endChar},
	}
}

// TestUnit_MergeLikePodman has the same input that was tried with Podman 6.2.1:
// --publish 2:2 --env A=1 --env B=2 --env C=3 docker.io/library/b:1
func TestUnit_MergeLikePodman(t *testing.T) {
	w := create(map[string]string{
		"/q/foo.container":           "[Container]\nImage=docker.io/library/a:1\nEnvironment=A=1\nPublishPort=1:1\n",
		"/q/foo.container.d/20.conf": "[Container]\nImage=docker.io/library/b:1\nEnvironment=B=2\nPublishPort=\nPublishPort=2:2\n",
		"/q/container.d/10.conf":     "[Container]\nEnvironment=C=3\n",
		"/q/container.d/20.conf":     "[Container]\nEnvironment=MASKED=1\n",
	})

	unit, found := w.Find("foo.container")
	require.True(t, found)
	assert.Equal(t, "Container", unit.Section)
	assert.ElementsMatch(t, []string{"A=1", "B=2", "C=3"}, values(unit.All("Container", "Environment")))
	assert.Equal(t, []string{"2:2"}, values(unit.All("Container", "PublishPort")))

	image, found := unit.Last("Container", "Image")
	require.True(t, found)
	assert.Equal(t, "docker.io/library/b:1", image.Value)
	assert.Equal(t, "/q/foo.container.d/20.conf", image.Path)

	_, found = unit.Last("Container", "Pod")
	assert.False(t, found)
}

func TestProperty_Ranges(t *testing.T) {
	file := ParseFile("/q/foo.container", "[Container]\nVolume=data.volume:/app\nImage= \\\n  foo.image\n")
	require.Len(t, file.Properties, 2)

	volume, image := file.Properties[0], file.Properties[1]
	assert.Equal(t, textRange(1, 0, 1, 23), volume.Range)
	assert.Equal(t, textRange(1, 7, 1, 23), volume.ValueRange)
	assert.Equal(t, textRange(1, 7, 1, 18), volume.PartRange("data.volume"))
	assert.Equal(t, textRange(1, 19, 1, 23), volume.PartRange("/app"))
	assert.Equal(t, volume.ValueRange, volume.PartRange("missing"))

	assert.Equal(t, "foo.image", image.Value)
	assert.Equal(t, textRange(3, 2, 3, 11), image.PartRange("foo.image"))
}

func TestWorkspace_Find(t *testing.T) {
	w := create(map[string]string{
		"/q/data@.volume":    "[Volume]\n",
		"/q/sub/foo.network": "[Network]\n",
		"/q/README.md":       "text",
	})

	for _, name := range []string{"data@.volume", "data@%i.volume", "data@test.volume", "foo.network"} {
		_, found := w.Find(name)
		assert.True(t, found, name)
	}
	for _, name := range []string{"data.volume", "README.md", "", "@", "foo@"} {
		_, found := w.Find(name)
		assert.False(t, found, name)
	}
	assert.Equal(t, []string{"/q/data@.volume", "/q/sub/foo.network"}, w.Files())
}

func TestWorkspace_UnitsOf(t *testing.T) {
	w := create(map[string]string{
		"/q/a.container":           "[Container]\n",
		"/q/b.container":           "[Container]\n",
		"/q/container.d/10.conf":   "[Container]\n",
		"/q/c.pod.d/10.conf":       "[Pod]\n",
		"/q/something.d/10.conf":   "[Container]\n",
		"/q/a.container.d/10.conf": "[Container]\n",
	})

	units := w.UnitsOf("/q/container.d/10.conf")
	require.Len(t, units, 1, "it is hidden in a.container")
	assert.Equal(t, "b.container", units[0].Name)

	units = w.UnitsOf("/q/c.pod.d/10.conf")
	require.Len(t, units, 1, "drop-in without Quadlet")
	assert.Equal(t, "pod", units[0].Type)

	assert.Empty(t, w.UnitsOf("/q/something.d/10.conf"))
	assert.Empty(t, w.UnitsOf("/q/missing.container"))
	assert.Len(t, w.ByType("container"), 2)
}

func TestWorkspace_ReferencesAndRelated(t *testing.T) {
	w := create(map[string]string{
		"/q/web.pod":                 "[Pod]\n",
		"/q/app.container":           "[Container]\nImage=app.image\nVolume=data.volume:/data\n",
		"/q/app.container.d/10.conf": "[Container]\nPod=web.pod\n",
		"/q/app.image":               "[Image]\n",
		"/q/alone.container":         "[Container]\nVolume=/host/foo.volume:/data\n",
	})

	references := w.ReferencesTo("web.pod")
	require.Len(t, references, 1)
	assert.Equal(t, "app.container", references[0].Unit.Name)
	assert.Equal(t, "Pod", references[0].Property.Name)
	assert.Empty(t, w.ReferencesTo("foo.volume"), "path on the host is not a Quadlet")

	// Image -> container -> pod
	assert.Equal(t, []string{"/q/app.container", "/q/app.container.d/10.conf", "/q/web.pod"}, w.Related("/q/app.image"))
	// Files that do not exist
	assert.Contains(t, w.Related("/q/data.volume"), "/q/app.container")
	assert.Contains(t, w.Related("/q/app.container.d/99.conf"), "/q/app.container")
	assert.Empty(t, w.Related("/q/alone.container"))
	assert.Empty(t, w.Related("/q/README.md"))
}

func TestDropinDirs(t *testing.T) {
	assert.Equal(t, []string{
		"foo-bar-baz.container.d", "foo-bar-.container.d", "foo-.container.d", "container.d",
	}, dropinDirs("foo-bar-baz.container"))
	assert.Equal(t, []string{"foo@a.pod.d", "foo@.pod.d", "pod.d"}, dropinDirs("foo@a.pod"))
}

func TestLoader(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(root, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
		return path
	}
	foo := write("foo.container", "[Container]\nImage=disk\n")
	volume := write("sub/data.volume", "[Volume]\n")
	write("a/b/c/deep.volume", "[Volume]\n")
	write(".git/hidden.volume", "[Volume]\n")

	image := func(w *Workspace) string {
		unit, found := w.Find("foo.container")
		require.True(t, found)
		property, _ := unit.Last("Container", "Image")
		return property.Value
	}

	loader := NewLoader()
	w := loader.Load(root, 2, nil)
	assert.Equal(t, []string{foo, volume}, w.Files())
	assert.Equal(t, "disk", image(w))

	// Unchanged file is not parsed again, the changed one is
	again := loader.Load(root, 2, nil)
	assert.Same(t, w.File(volume), again.File(volume))
	write("foo.container", "[Container]\nImage=newer\n")
	require.NoError(t, os.Chtimes(foo, time.Now(), time.Now().Add(time.Second)))
	assert.Equal(t, "newer", image(loader.Load(root, 2, nil)))

	// Open document wins, even if it is not saved, but only inside of the root
	newFile := filepath.Join(root, "new.pod")
	w = loader.Load(root, 2, map[string]systemd.Parser{
		foo:                 systemd.NewParserFromMemory(foo, "[Container]\nImage=editor\n"),
		newFile:             systemd.NewParserFromMemory(newFile, "[Pod]\n"),
		"/other/some.image": systemd.NewParserFromMemory("", "[Image]\n"),
	})
	assert.Equal(t, "editor", image(w))
	assert.Equal(t, []string{foo, newFile, volume}, w.Files())

	require.NoError(t, os.Remove(volume))
	assert.Equal(t, []string{foo}, loader.Load(root, 2, nil).Files())

	assert.Empty(t, loader.Load(filepath.Join(root, "missing"), 2, nil).Files())
}

func TestPathFromURI(t *testing.T) {
	assert.Equal(t, "/q/web@.container", PathFromURI("file:///q/web%40.container"))
	assert.Equal(t, "/q/foo%.container", PathFromURI("file:///q/foo%.container"), "invalid encoding")
	assert.Equal(t, "/q/foo%40.container", PathFromURI("/q/foo%40.container"), "it is not an URI")
}
