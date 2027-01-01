// Package documents reads and parsing continousily the content of the Quadlet files.
package documents

import (
	"strings"
	"sync"

	"code.thinkaboutit.tech/pandora/systemd-file.gopack/encoding/systemd"
)

type Documents struct {
	mu      sync.RWMutex
	files   map[string]string
	parsers map[string]systemd.Parser
}

func NewDocuments() Documents {
	return Documents{
		files:   make(map[string]string),
		parsers: make(map[string]systemd.Parser),
	}
}

func (d *Documents) ListFileNames() []string {
	d.mu.RLock()
	keys := make([]string, 0, len(d.files))
	for k := range d.files {
		keys = append(keys, k)
	}
	d.mu.RUnlock()

	return keys
}

// Add stores the document and parses it. They are updated together, so readers
// never see a parsed content that belongs to an older text.
func (d *Documents) Add(uri, text string) {
	uri = strings.TrimPrefix(uri, "file://")

	d.mu.Lock()
	defer d.mu.Unlock()

	if old, exists := d.files[uri]; exists && old == text {
		return
	}
	d.files[uri] = text
	d.parsers[uri] = systemd.NewParserFromMemory(uri, text)
}

func (d *Documents) Delete(uri string) {
	d.mu.Lock()
	uri = strings.TrimPrefix(uri, "file://")
	delete(d.files, uri)
	delete(d.parsers, uri)
	d.mu.Unlock()
}

func (d *Documents) Read(uri string) string {
	d.mu.RLock()
	uri = strings.TrimPrefix(uri, "file://")
	text := d.files[uri]
	d.mu.RUnlock()

	return text
}

// ReadQuadlet returns with the parsed file. If the document is not open, then it
// returns with an empty one.
func (d *Documents) ReadQuadlet(uri string) systemd.FileNode {
	d.mu.RLock()
	uri = strings.TrimPrefix(uri, "file://")
	file := d.parsers[uri].File
	d.mu.RUnlock()

	if file == nil {
		return systemd.FileNode{}
	}
	return *file
}

func (d *Documents) ReadParser(uri string) systemd.Parser {
	d.mu.RLock()
	uri = strings.TrimPrefix(uri, "file://")
	text := d.parsers[uri]
	d.mu.RUnlock()

	return text
}

func (d *Documents) ReadLexerTokens(uri string) []systemd.Token {
	d.mu.RLock()
	uri = strings.TrimPrefix(uri, "file://")
	text := d.parsers[uri].LexerTokens
	d.mu.RUnlock()

	return text
}

func (d *Documents) CheckURI(uri string) (string, bool) {
	d.mu.RLock()
	uri = strings.TrimPrefix(uri, "file://")
	text, ok := d.files[uri]
	d.mu.RUnlock()

	return text, ok
}
