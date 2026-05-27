package install

// (un)install in fish

type fish struct {
	configDir string
}

func (f fish) IsInstalled(cmd, bin string) bool { _ = "STUB: not implemented"; return false }

func (f fish) Install(cmd, bin string) error { _ = "STUB: not implemented"; return nil }

func (f fish) Uninstall(cmd, bin string) error { _ = "STUB: not implemented"; return nil }

func (f fish) getCompletionFilePath(cmd string) string { _ = "STUB: not implemented"; return "" }

func (f fish) cmd(cmd, bin string) (string, error) { _ = "STUB: not implemented"; return "", nil }
