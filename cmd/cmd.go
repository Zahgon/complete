// Package cmd used for command line options for the complete tool
package cmd

import (
	"flag"
)

// CLI for command line
type CLI struct {
	Name          string
	InstallName   string
	UninstallName string

	install   bool
	uninstall bool
	yes       bool
}

const (
	defaultInstallName   = "install"
	defaultUninstallName = "uninstall"
)

// Run is used when running complete in command line mode.
// this is used when the complete is not completing words, but to
// install it or uninstall it.
func (f *CLI) Run() bool { _ = "STUB: not implemented"; return false }

// non of the action flags matched,
// returning false should make the real program execute

// prompt use for approval
// exit if approval was not given
func (f *CLI) prompt() { _ = "STUB: not implemented"; return }

// AddFlags adds the CLI flags to the flag set.
// If flags is nil, the default command line flags will be taken.
// Pass non-empty strings as installName and uninstallName to override the default
// flag names.
func (f *CLI) AddFlags(flags *flag.FlagSet) { _ = "STUB: not implemented"; return }

// validate the CLI
func (f *CLI) validate() error { _ = "STUB: not implemented"; return nil }

// action name according to the CLI values.
func (f *CLI) action() string { _ = "STUB: not implemented"; return "" }
