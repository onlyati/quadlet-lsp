package workspace

import (
	"io/fs"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"code.thinkaboutit.tech/pandora/systemd-file.gopack/encoding/systemd"
	"github.com/onlyati/quadlet-lsp/internal/utils"
)

// Loader creates workspaces from a directory. It remembers the parsed files,
// so only the changed ones are read again.
type Loader struct {
	mu    sync.Mutex
	cache map[string]cachedFile
}

type cachedFile struct {
	modTime time.Time
	size    int64
	file    *File
}

func NewLoader() *Loader {
	return &Loader{cache: map[string]cachedFile{}}
}

// Load reads the Quadlets from the directory. The documents that are open in the
// editor are used instead of the file on the disk. Key of the open documents is
// their path.
func (l *Loader) Load(root string, level int, open map[string]systemd.Parser) *Workspace {
	l.mu.Lock()
	defer l.mu.Unlock()

	root = filepath.Clean(root)
	files := map[string]*File{}
	cache := map[string]cachedFile{}

	if _, err := os.Stat(root); err != nil {
		log.Printf("failed to read workspace: %s", err.Error())
		return New()
	}

	err := utils.QuadletWalkDir(root, level, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			// For example no permission or removed meanwhile, rest still can be read
			log.Printf("failed to read %s: %s", path, err.Error())
			return nil
		}
		if entry.IsDir() || TypeOf(path) == "" {
			return nil
		}
		if _, found := open[path]; found {
			return nil
		}

		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			return nil
		}
		cached, found := l.cache[path]
		if !found || !cached.modTime.Equal(info.ModTime()) || cached.size != info.Size() {
			content, err := os.ReadFile(path)
			if err != nil {
				log.Printf("failed to read %s: %s", path, err.Error())
				return nil
			}
			cached = cachedFile{info.ModTime(), info.Size(), ParseFile(path, string(content))}
		}
		cache[path] = cached
		files[path] = cached.file
		return nil
	})
	if err != nil {
		log.Printf("failed to read workspace: %s", err.Error())
	}
	l.cache = cache // This also forgets the deleted files

	for path, parsed := range open {
		if isInside(root, level, path) {
			files[path] = NewFile(path, parsed)
		}
	}

	list := make([]*File, 0, len(files))
	for _, f := range files {
		list = append(list, f)
	}
	return New(list...)
}

// isInside tells that the file would be found by walking on the directory.
func isInside(root string, level int, path string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil || strings.HasPrefix(relative, "..") {
		return false
	}
	if strings.Count(relative, string(filepath.Separator)) > level {
		return false
	}
	// Hidden directories are not read, see utils.QuadletWalkDir
	return !strings.HasPrefix(relative, ".") || !strings.Contains(relative, string(filepath.Separator))
}

// PathFromURI converts the URI that is received from the editor to path. If it
// is already a path, then it remains the same.
func PathFromURI(uri string) string {
	path, isURI := strings.CutPrefix(uri, "file://")
	if isURI {
		// Some editors encode special characters, like '@' to '%40'
		if decoded, err := url.PathUnescape(path); err == nil {
			path = decoded
		}
	}
	return filepath.Clean(path)
}
