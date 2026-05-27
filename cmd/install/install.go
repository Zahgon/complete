package install

type installer interface {
	IsInstalled(cmd, bin string) bool
	Install(cmd, bin string) error
	Uninstall(cmd, bin string) error
}

// Install complete command given:
// cmd: is the command name
func Install(cmd string) error { _ = "STUB: not implemented"; return nil }

// IsInstalled returns true if the completion
// for the given cmd is installed.
func IsInstalled(cmd string) bool { _ = "STUB: not implemented"; return false }

// Uninstall complete command given:
// cmd: is the command name
func Uninstall(cmd string) error { _ = "STUB: not implemented"; return nil }

func installers() (i []installer) {
	_ = "STUB: not implemented"
	// The list of bash config files candidates where it is
	// possible to install the completion command.
	return nil
}

func fishConfigDir() string { _ = "STUB: not implemented"; return "" }

func getConfigHomePath() string { _ = "STUB: not implemented"; return "" }

func getBinaryPath() (string, error) { _ = "STUB: not implemented"; return "", nil }

func rcFile(name string) string { _ = "STUB: not implemented"; return "" }
