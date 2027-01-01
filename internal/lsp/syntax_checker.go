package lsp

import (
	"slices"
	"sync"
	"time"

	"code.thinkaboutit.tech/pandora/systemd-file.gopack/encoding/systemd"
	"github.com/onlyati/quadlet-lsp/internal/documents"
	"github.com/onlyati/quadlet-lsp/internal/syntax"
	"github.com/onlyati/quadlet-lsp/internal/utils"
	"github.com/onlyati/quadlet-lsp/internal/workspace"
	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// workspaceChecker performs the syntax checks on the open files.
type workspaceChecker struct {
	mu       sync.Mutex // Only one check can run, so an older result cannot override a newer
	loader   *workspace.Loader
	previous *workspace.Workspace
}

var checker = workspaceChecker{loader: workspace.NewLoader()}

// scheduleCheck checks the file and the related ones, if there is no further
// change for a short time.
func scheduleCheck(ctx *glsp.Context, uri string) {
	diagDebouncer.Debounce(uri, 10*time.Millisecond, func() {
		path := workspace.PathFromURI(uri)
		checker.check(&docs, config, publisher(ctx), func(current, previous *workspace.Workspace) []string {
			// Use the previous state too, because the change could remove a reference
			paths := append([]string{path}, current.Related(path)...)
			return append(paths, previous.Related(path)...)
		})
	})
}

// checkAllOpenFiles checks all files that are open in the editor.
func checkAllOpenFiles(ctx *glsp.Context) {
	checker.check(&docs, config, publisher(ctx), nil)
}

// SyntaxCheckOnSave checks the file after it is saved.
func SyntaxCheckOnSave(ctx *glsp.Context, params *protocol.DidSaveTextDocumentParams) error {
	scheduleCheck(ctx, string(params.TextDocument.URI))
	return nil
}

func publisher(ctx *glsp.Context) func(protocol.PublishDiagnosticsParams) {
	return func(params protocol.PublishDiagnosticsParams) {
		ctx.Notify(protocol.ServerTextDocumentPublishDiagnostics, params)
	}
}

// check runs the syntax rules on the open files. If selected is specified, then
// only those files are checked that it returns with.
func (c *workspaceChecker) check(
	docs *documents.Documents,
	config *utils.QuadletConfig,
	publish func(protocol.PublishDiagnosticsParams),
	selected func(current, previous *workspace.Workspace) []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	config.Mu.RLock()
	root, level := config.WorkspaceRoot, *config.Project.DirLevel
	config.Mu.RUnlock()

	open := docs.List()
	parsers := make(map[string]systemd.Parser, len(open))
	for _, doc := range open {
		parsers[workspace.PathFromURI(doc.URI)] = doc.Parser
	}

	current := c.loader.Load(root, level, parsers)
	if c.previous == nil {
		c.previous = current
	}
	var paths []string
	if selected != nil {
		paths = selected(current, c.previous)
	}
	c.previous = current

	for _, doc := range open {
		if selected != nil && !slices.Contains(paths, workspace.PathFromURI(doc.URI)) {
			continue
		}
		diags := syntax.NewSyntaxChecker(doc.Text, doc.URI).WithWorkspace(current).RunAll(config)
		if diags == nil {
			diags = []protocol.Diagnostic{} // It must be sent to clear the earlier ones
		}
		publish(protocol.PublishDiagnosticsParams{URI: doc.URI, Diagnostics: diags})
	}
}
