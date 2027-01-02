// Package documents reads and parsing continousily the content of the Quadlet files.
package documents

import (
	"strings"
	"sync"

	"code.thinkaboutit.tech/pandora/systemd-file.gopack/encoding/systemd"
)

type Documents struct {
	mu      sync.RWMutex
	uris    map[string]string // Original URI of the documents
	files   map[string]string
	parsers map[string]systemd.Parser
}

func NewDocuments() Documents {
	return Documents{
		uris:    make(map[string]string),
		files:   make(map[string]string),
		parsers: make(map[string]systemd.Parser),
	}
}

// Document is the content of an open document.
type Document struct {
	URI    string // Same as what was received from the editor
	Text   string
	Parser systemd.Parser
}

// List returns with all open documents.
func (d *Documents) List() []Document {
	d.mu.RLock()
	defer d.mu.RUnlock()

	list := make([]Document, 0, len(d.files))
	for key, text := range d.files {
		list = append(list, Document{URI: d.uris[key], Text: text, Parser: d.parsers[key]})
	}
	return list
}

// Add stores the document and parses it. They are updated together, so readers
// never see a parsed content that belongs to an older text.
func (d *Documents) Add(uri, text string) {
	originalURI := uri
	uri = strings.TrimPrefix(uri, "file://")

	d.mu.Lock()
	defer d.mu.Unlock()

	if old, exists := d.files[uri]; exists && old == text {
		return
	}
	d.uris[uri] = originalURI
	d.files[uri] = text
	d.parsers[uri] = systemd.NewParserFromMemory(uri, text)
}

func (d *Documents) Delete(uri string) {
	d.mu.Lock()
	uri = strings.TrimPrefix(uri, "file://")
	delete(d.uris, uri)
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
