package cli

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/onlyati/quadlet-lsp/internal/syntax"
	"github.com/onlyati/quadlet-lsp/internal/utils"
	"github.com/onlyati/quadlet-lsp/internal/workspace"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// ErrProblemsFound is returned when the check itself was successful, but it
// found at least one problem that is more severe than information.
var ErrProblemsFound = errors.New("problems found")

// runCheckCLI Run syntax checks on specific directory from command line.
// This funtion walk through the specified directory and perform all registers
// syntax check. It respect disabled checks normally.
func runCheckCLI(args []string, commander utils.Commander) ([]string, error) {
	log.SetOutput(io.Discard)

	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	checkCfg, err := utils.LoadConfig(cwd, commander)
	if err != nil {
		return nil, err
	}

	// If directory is specified, then that is the workspace
	root := checkCfg.WorkspaceRoot
	if len(args) == 1 && args[0] != "." {
		root, err = filepath.Abs(args[0])
		if err != nil {
			return nil, err
		}
		checkCfg.WorkspaceRoot = root
	}

	stat, err := os.Stat(root)
	if err != nil {
		return nil, err
	}

	if !stat.IsDir() {
		return nil, errors.New("parameter must be a directory")
	}

	quadlets := workspace.NewLoader().Load(root, *checkCfg.Project.DirLevel, nil)

	files := quadlets.Files()
	diags := map[string][]protocol.Diagnostic{}
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		diags[file] = syntax.NewSyntaxChecker(string(content), file).
			WithWorkspace(quadlets).
			RunAll(checkCfg)
	}

	output := []string{}
	line := fmt.Sprintf(
		"%-40s, %-18s, %-13s, %s",
		"File",
		"QSR number",
		"Range",
		"Message",
	)
	output = append(output, line)

	found := false
	for _, file := range files {
		name, err := filepath.Rel(root, file)
		if err != nil {
			name = file
		}
		for _, diag := range diags[file] {
			if *diag.Severity != protocol.DiagnosticSeverityInformation {
				found = true
			}
			line := fmt.Sprintf(
				"%-40s, %-18s, %02d.%03d-%02d.%03d, %s",
				name,
				*diag.Source,
				diag.Range.Start.Line, diag.Range.Start.Character,
				diag.Range.End.Line, diag.Range.End.Character,
				diag.Message,
			)
			output = append(output, line)
		}
	}

	if found {
		return output, ErrProblemsFound
	}
	return output, nil
}
