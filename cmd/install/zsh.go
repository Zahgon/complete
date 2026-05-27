package install

// (un)install in zsh
// basically adds/remove from .zshrc:
//
// autoload -U +X bashcompinit && bashcompinit"
// complete -C </path/to/completion/command> <command>
type zsh struct {
	rc string
}

func (z zsh) IsInstalled(cmd, bin string) bool { _ = "STUB: not implemented"; return false }

func (z zsh) Install(cmd, bin string) error { _ = "STUB: not implemented"; return nil }

func (z zsh) Uninstall(cmd, bin string) error { _ = "STUB: not implemented"; return nil }

func (zsh) cmd(cmd, bin string) string { _ = "STUB: not implemented"; return "" }
