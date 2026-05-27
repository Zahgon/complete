package complete

// Args describes command line arguments
type Args struct {
	// All lists of all arguments in command line (not including the command itself)
	All []string
	// Completed lists of all completed arguments in command line,
	// If the last one is still being typed - no space after it,
	// it won't appear in this list of arguments.
	Completed []string
	// Last argument in command line, the one being typed, if the last
	// character in the command line is a space, this argument will be empty,
	// otherwise this would be the last word.
	Last string
	// LastCompleted is the last argument that was fully typed.
	// If the last character in the command line is space, this would be the
	// last word, otherwise, it would be the word before that.
	LastCompleted string
}

// Directory gives the directory of the current written
// last argument if it represents a file name being written.
// in case that it is not, we fall back to the current directory.
//
// Deprecated.
func (a Args) Directory() string { _ = "STUB: not implemented"; return "" }

func newArgs(line string) Args { _ = "STUB: not implemented"; return *new(Args) }

// splitFields returns a list of fields from the given command line.
// If the last character is space, it appends an empty field in the end
// indicating that the field before it was completed.
// If the last field is of the form "a=b", it splits it to two fields: "a", "b",
// So it can be completed.
func splitFields(line string) []string { _ = "STUB: not implemented"; return nil }

// Add empty field if the last field was completed.

// Treat the last field if it is of the form "a=b"

func splitLastEqual(line []string) []string { _ = "STUB: not implemented"; return nil }

// from returns a copy of Args of all arguments after the i'th argument.
func (a Args) from(i int) Args { _ = "STUB: not implemented"; return *new(Args) }

func removeLast(a []string) []string { _ = "STUB: not implemented"; return nil }

func last(args []string) string { _ = "STUB: not implemented"; return "" }
