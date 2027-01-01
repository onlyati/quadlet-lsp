// Package syntax
//
// This package stores everything that is related to syntax checkint.
package syntax

import (
	"slices"
	"strings"
	"sync"

	"code.thinkaboutit.tech/pandora/systemd-file.gopack/encoding/systemd"
	"github.com/onlyati/quadlet-lsp/internal/utils"
	"github.com/onlyati/quadlet-lsp/internal/workspace"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

var (
	infoDiag = protocol.DiagnosticSeverityInformation
	warnDiag = protocol.DiagnosticSeverityWarning
	errDiag  = protocol.DiagnosticSeverityError
)

type SyntaxChecker struct {
	documentText string
	uri          string
	checks       []rule
	commander    utils.Commander
	config       *utils.QuadletConfig
	workspace    *workspace.Workspace
}

// rules are the syntax rules that use the parsed content.
var rules = []Rule{}

// rule is the old style rule. It remains only until all of them are moved to the
// 'rules' list.
type rule struct {
	name string
	fn   func(SyntaxChecker) []protocol.Diagnostic
}

func NewSyntaxChecker(documentText, uri string) SyntaxChecker {
	return SyntaxChecker{
		documentText: documentText,
		uri:          uri,
		checks: []rule{
			{"qsr001", qsr001},
			{"qsr002", qsr002},
			{"qsr003", qsr003},
			{"qsr004", qsr004},
			{"qsr005", qsr005},
			{"qsr006", qsr006},
			{"qsr007", qsr007},
			{"qsr008", qsr008},
			{"qsr009", qsr009},
			{"qsr010", qsr010},
			{"qsr011", qsr011},
			{"qsr012", qsr012},
			{"qsr013", qsr013},
			{"qsr014", qsr014},
			{"qsr015", qsr015},
			{"qsr016", qsr016},
			{"qsr017", qsr017},
			{"qsr018", qsr018},
			{"qsr019", qsr019},
			{"qsr020", qsr020},
			{"qsr021", qsr021},
			{"qsr022", qsr022},
			{"qsr023", qsr023},
			{"qsr024", qsr024},
			{"qsr025", qsr025},
			{"qsr026", qsr026},
			{"qsr027", qsr027},
		},
		commander: utils.CommandExecutor{},
	}
}

// WithWorkspace sets the workspace for the rules. Without this, the checker
// reads the other files from the disk.
func (s SyntaxChecker) WithWorkspace(w *workspace.Workspace) SyntaxChecker {
	s.workspace = w
	return s
}

func (s SyntaxChecker) RunAll(config *utils.QuadletConfig) []protocol.Diagnostic {
	s.config = config

	config.Mu.RLock()
	disabled := slices.Clone(config.Disable)
	podman := config.Podman
	root := config.WorkspaceRoot
	level := *config.Project.DirLevel
	config.Mu.RUnlock()
	disabled = append(disabled, disabledByFile(s.documentText)...)

	// Collect what has to be executed
	path := workspace.PathFromURI(s.uri)
	if s.workspace == nil {
		s.workspace = workspace.NewLoader().Load(root, level, map[string]systemd.Parser{
			path: systemd.NewParserFromMemory(path, s.documentText),
		})
	}
	if s.workspace.File(path) == nil {
		// File is outside of the workspace, then it cannot see the others
		s.workspace = workspace.New(workspace.ParseFile(path, s.documentText))
	}

	var checks []func() []protocol.Diagnostic
	for _, check := range s.checks {
		if !slices.Contains(disabled, check.name) {
			checks = append(checks, func() []protocol.Diagnostic { return check.fn(s) })
		}
	}
	for _, r := range rules {
		if !slices.Contains(disabled, r.ID) {
			checks = append(checks, func() []protocol.Diagnostic {
				return r.run(s.workspace, path, podman, s.commander)
			})
		}
	}

	// Perform the syntax check
	var wg sync.WaitGroup
	results := make([][]protocol.Diagnostic, len(checks))
	for i, check := range checks {
		wg.Go(func() { results[i] = check() })
	}
	wg.Wait()

	return slices.Concat(results...)
}

// disabledByFile lists the rules that are disabled by the comments at the
// beginning of the file.
func disabledByFile(text string) []string {
	var disabled []string
	for line := range strings.SplitSeq(text, "\n") {
		if !strings.HasPrefix(line, "# disable-qsr:") && !strings.HasPrefix(line, "; disable-qsr:") {
			break
		}
		disabled = append(disabled, strings.Fields(line)...)
	}
	return disabled
}
