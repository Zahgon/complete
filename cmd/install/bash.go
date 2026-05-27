package install

// (un)install in bash
// basically adds/remove from .bashrc:
//
// complete -C </path/to/completion/command> <command>
type bash struct {
	rc string
}

func (b bash) IsInstalled(cmd, bin string) bool { _ = "STUB: not implemented"; return false }

func (b bash) Install(cmd, bin string) error { _ = "STUB: not implemented"; return nil }

func (b bash) Uninstall(cmd, bin string) error { _ = "STUB: not implemented"; return nil }

func (bash) cmd(cmd, bin string) string { _ = "STUB: not implemented"; return "" }
