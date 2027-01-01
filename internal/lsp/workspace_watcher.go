package lsp

import (
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
	"github.com/onlyati/quadlet-lsp/internal/utils"
	"github.com/onlyati/quadlet-lsp/internal/workspace"
	"github.com/tliron/glsp"
)

// startWorkspaceWatcher watches the Quadlet files, so changes that are made
// outside of the editor are noticed.
func startWorkspaceWatcher(ctx *glsp.Context, root string, level int) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Println("failed to create watcher:", err)
		return
	}

	go watchWorkspace(
		watcher, root, level,
		func(path string) { scheduleCheck(ctx, "file://"+path) },
		func() { checkAllOpenFiles(ctx) },
	)
}

// watchWorkspace calls onFile when a Quadlet or drop-in is changed, and calls
// onDirectory when a whole directory is appeared or disappeared.
func watchWorkspace(watcher *fsnotify.Watcher, root string, level int, onFile func(string), onDirectory func()) {
	root = filepath.Clean(root)
	directories := map[string]struct{}{}

	watchDirectories := func() {
		if _, err := os.Stat(root); err != nil {
			return
		}
		_ = utils.QuadletWalkDir(root, level, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || !entry.IsDir() {
				return nil
			}
			if _, watched := directories[path]; watched {
				return nil
			}
			if err := watcher.Add(path); err != nil {
				log.Println("failed to add", path, "to watcher:", err)
				return nil
			}
			directories[path] = struct{}{}
			return nil
		})
	}
	watchDirectories()

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			if !event.Has(fsnotify.Create | fsnotify.Write | fsnotify.Remove | fsnotify.Rename) {
				continue
			}

			if _, watched := directories[event.Name]; watched {
				if event.Has(fsnotify.Remove | fsnotify.Rename) {
					for path := range directories {
						if path == event.Name || strings.HasPrefix(path, event.Name+string(filepath.Separator)) {
							_ = watcher.Remove(path) // Renamed one is still watched with the old name
							delete(directories, path)
						}
					}
					onDirectory()
				}
				continue
			}
			if event.Has(fsnotify.Create) {
				if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
					watchDirectories()
					onDirectory()
					continue
				}
			}
			if workspace.TypeOf(event.Name) != "" {
				onFile(event.Name)
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Println("watcher error:", err)
		}
	}
}
