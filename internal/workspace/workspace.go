package workspace

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/onlyati/quadlet-lsp/internal/utils"
)

const (
	QuadletTypeArtifact  = "artifact"
	QuadletTypeBuild     = "build"
	QuadletTypeContainer = "container"
	QuadletTypeImage     = "image"
	QuadletTypeKube      = "kube"
	QuadletTypeNetwork   = "network"
	QuadletTypePod       = "pod"
	QuadletTypeVolume    = "volume"
)

// Types are the supported Quadlet types, same as their file extension.
var Types = []string{
	"artifact", "build", "container", "image", "kube", "network", "pod", "volume",
}

// referenceProperties are those where another Quadlet can be specified.
var referenceProperties = []string{"Image", "Network", "Pod", "Volume"}

// Unit is a Quadlet merged with its drop-ins.
type Unit struct {
	Name    string  // Name of the Quadlet, for example: foo.container
	Type    string  // Type of the Quadlet, for example: container
	Section string  // Section that belongs to the type, for example: Container
	Files   []*File // The Quadlet and its drop-ins in the order as they are applied
}

// HasSection tells if the Quadlet or any of its drop-ins has the section.
func (u *Unit) HasSection(section string) bool {
	return slices.ContainsFunc(u.Files, func(f *File) bool { return f.HasSection(section) })
}

// All returns with the properties that are effective after the drop-ins are
// merged. Use this if the property can be specified more than once. Like in
// Podman, an empty value drops the previous ones.
func (u *Unit) All(section string, names ...string) []Property {
	return effective(u.Files, section, names)
}

// Last returns with the property that wins after the drop-ins are merged. Use
// this if the property can have only one value.
func (u *Unit) Last(section, name string) (Property, bool) {
	return last(u.All(section, name))
}

// Reference tells which property of which Quadlet refers to another one.
type Reference struct {
	Unit     *Unit
	Property Property
}

// Workspace is a snapshot about the Quadlets, it does not change after it is
// created.
type Workspace struct {
	files map[string]*File
	units []*Unit // Ordered by path
}

// New creates a workspace from the specified files. Files that are neither
// Quadlets nor drop-ins are ignored.
func New(files ...*File) *Workspace {
	w := &Workspace{files: map[string]*File{}}
	for _, f := range files {
		if TypeOf(f.Path) != "" {
			w.files[f.Path] = f
		}
	}

	paths := make([]string, 0, len(w.files))
	dropins := map[string][]*File{} // Key is the name of the directory
	for path := range w.files {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	for _, path := range paths {
		if isDropin(path) {
			dir := filepath.Base(filepath.Dir(path))
			dropins[dir] = append(dropins[dir], w.files[path])
		}
	}

	for _, path := range paths {
		if isDropin(path) {
			continue
		}
		unit := newUnit(filepath.Base(path), w.files[path])

		// If more directories have file with the same name, then only the one
		// from the most specific directory is used. The remaining files are
		// applied in order of their name, the directory does not matter.
		byName := map[string]*File{}
		for _, dir := range dropinDirs(unit.Name) {
			for _, f := range dropins[dir] {
				if _, exists := byName[filepath.Base(f.Path)]; !exists {
					byName[filepath.Base(f.Path)] = f
				}
			}
		}
		names := make([]string, 0, len(byName))
		for name := range byName {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			unit.Files = append(unit.Files, byName[name])
		}

		w.units = append(w.units, unit)
	}

	return w
}

func newUnit(name string, files ...*File) *Unit {
	quadletType := strings.TrimPrefix(filepath.Ext(name), ".")
	return &Unit{
		Name:    name,
		Type:    quadletType,
		Section: utils.FirstCharacterToUpper(quadletType),
		Files:   files,
	}
}

// Files returns with the path of all Quadlets and the drop-ins they use.
func (w *Workspace) Files() []string {
	var paths []string
	for _, unit := range w.units {
		for _, f := range unit.Files {
			paths = append(paths, f.Path)
		}
	}
	slices.Sort(paths)
	return slices.Compact(paths)
}

// File returns with the file on the specified path, or nil if it does not exist.
func (w *Workspace) File(path string) *File {
	return w.files[filepath.Clean(path)]
}

// Find looks for a Quadlet by its name, like 'foo.volume'. In case of a
// template, 'foo@bar.volume' finds the 'foo@.volume' too.
func (w *Workspace) Find(name string) (*Unit, bool) {
	for _, n := range []string{name, templateName(name)} {
		for _, unit := range w.units {
			if unit.Name == n {
				return unit, true
			}
		}
	}
	return nil, false
}

// ByType returns with all Quadlets with the specified type, like 'container'.
func (w *Workspace) ByType(quadletType string) []*Unit {
	var units []*Unit
	for _, unit := range w.units {
		if unit.Type == quadletType {
			units = append(units, unit)
		}
	}
	return units
}

// UnitsOf returns with the Quadlets that use the file. It can be more if the
// file is a drop-in. If a drop-in has no Quadlet, or hidden by another drop-in,
// then it is handled as it would be alone.
func (w *Workspace) UnitsOf(path string) []*Unit {
	file := w.File(path)
	if file == nil {
		return nil
	}

	var units []*Unit
	for _, unit := range w.units {
		if slices.Contains(unit.Files, file) {
			units = append(units, unit)
		}
	}
	if len(units) == 0 {
		name := strings.TrimSuffix(filepath.Base(filepath.Dir(file.Path)), ".d")
		if !strings.Contains(name, ".") {
			name = "." + name
		}
		units = append(units, newUnit(name, file))
	}
	return units
}

// ReferencesTo looks for which Quadlets refer to the specified name. The name
// does not have to exist.
func (w *Workspace) ReferencesTo(name string) []Reference {
	var references []Reference
	for _, unit := range w.units {
		for _, property := range unit.All(unit.Section, referenceProperties...) {
			target := referenceTarget(property.Value)
			if target != "" && (target == name || templateName(target) == name) {
				references = append(references, Reference{Unit: unit, Property: property})
			}
		}
	}
	return references
}

// Related returns with all files that are connected to the specified one, via
// drop-ins or references, directly or indirectly. The file itself is not
// included and it does not have to exist, so it can be used after a delete.
func (w *Workspace) Related(path string) []string {
	path = filepath.Clean(path)

	var queue []string
	if isDropin(path) {
		dir := filepath.Base(filepath.Dir(path))
		for _, unit := range w.units {
			if slices.Contains(dropinDirs(unit.Name), dir) {
				queue = append(queue, unit.Name)
			}
		}
	} else if TypeOf(path) != "" {
		queue = append(queue, filepath.Base(path))
	}

	var paths []string
	seen := map[string]struct{}{}
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		if _, done := seen[name]; done {
			continue
		}
		seen[name] = struct{}{}

		for _, reference := range w.ReferencesTo(name) {
			queue = append(queue, reference.Unit.Name)
		}
		for _, unit := range w.units {
			if unit.Name != name {
				continue
			}
			for _, f := range unit.Files {
				if f.Path != path {
					paths = append(paths, f.Path)
				}
			}
			for _, property := range unit.All(unit.Section, referenceProperties...) {
				if target, found := w.Find(referenceTarget(property.Value)); found {
					queue = append(queue, target.Name)
				}
			}
		}
	}

	slices.Sort(paths)
	return slices.Compact(paths)
}

// TypeOf returns with the type of Quadlet that the file belongs to, or empty
// string if it is neither a Quadlet nor a drop-in.
func TypeOf(path string) string {
	name := filepath.Base(path)
	if isDropin(path) {
		name = strings.TrimSuffix(filepath.Base(filepath.Dir(path)), ".d")
	}
	quadletType := name[strings.LastIndex(name, ".")+1:]
	if quadletType == name && !isDropin(path) {
		return "" // File without extension, for example: container
	}
	if slices.Contains(Types, quadletType) {
		return quadletType
	}
	return ""
}

func isDropin(path string) bool {
	return filepath.Ext(path) == ".conf" && strings.HasSuffix(filepath.Dir(path), ".d")
}

// dropinDirs lists the directory names where a Quadlet can have drop-ins, the
// most specific is the first. For example, in case of 'foo-bar.container':
// foo-bar.container.d, foo-.container.d, container.d
func dropinDirs(name string) []string {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)

	dirs := []string{name + ".d"}
	if template := templateName(name); template != name {
		dirs = append(dirs, template+".d")
	}
	for i := len(base) - 1; i > 0; i-- {
		if base[i] == '-' && i != len(base)-1 {
			dirs = append(dirs, base[:i+1]+ext+".d")
		}
	}
	return append(dirs, strings.TrimPrefix(ext, ".")+".d")
}

// referenceTarget returns with the name of Quadlet from values like
// 'foo.volume:/data:ro'. If value is not a Quadlet then returns empty string.
func referenceTarget(value string) string {
	name, _, _ := strings.Cut(value, ":")
	if strings.Contains(name, "/") || isDropin(name) || TypeOf(name) == "" {
		return ""
	}
	return name
}

// templateName converts 'foo@bar.volume' to 'foo@.volume', other names are
// not changed.
func templateName(name string) string {
	at, ext := strings.Index(name, "@"), filepath.Ext(name)
	if at < 0 || len(name)-len(ext) < at {
		return name
	}
	return name[:at+1] + ext
}
