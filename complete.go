package complete

import (
	"io"

	"github.com/posener/complete/cmd"
)

const (
	envLine  = "COMP_LINE"
	envPoint = "COMP_POINT"
	envDebug = "COMP_DEBUG"
)

// Complete structs define completion for a command with CLI options
type Complete struct {
	Command Command
	cmd.CLI
	Out io.Writer
}

// New creates a new complete command.
// name is the name of command we want to auto complete.
// IMPORTANT: it must be the same name - if the auto complete
// completes the 'go' command, name must be equal to "go".
// command is the struct of the command completion.
func New(name string, command Command) *Complete { _ = "STUB: not implemented"; return nil }

// Run runs the completion and add installation flags beforehand.
// The flags are added to the main flag CommandLine variable.
func (c *Complete) Run() bool { _ = "STUB: not implemented"; return false }

// Complete a command from completion line in environment variable,
// and print out the complete options.
// returns success if the completion ran or if the cli matched
// any of the given flags, false otherwise
// For installation: it assumes that flags were added and parsed before
// it was called.
func (c *Complete) Complete() bool { _ = "STUB: not implemented"; return false }

// make sure flags parsed,
// in case they were not added in the main program

// filter only options that match the last argument

func getEnv() (line string, point int, ok bool) { _ = "STUB: not implemented"; return "", 0, false }

// If failed parsing point for some reason, set it to point
// on the end of the line.

func (c *Complete) output(options []string) {
	_ = "STUB: not implemented"
	// stdout of program defines the complete options
	return
}
