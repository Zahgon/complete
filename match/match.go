// Package match contains matchers that decide if to apply completion.
//
// This package is deprecated.
package match

// Match matches two strings
// it is used for comparing a term to the last typed
// word, the prefix, and see if it is a possible auto complete option.
//
// Deprecated.
type Match func(term, prefix string) bool

// Prefix is a simple Matcher, if the word is it's prefix, there is a match
// Match returns true if a has the prefix as prefix
//
// Deprecated.
func Prefix(long, prefix string) bool { _ = "STUB: not implemented"; return false }

// File returns true if prefix can match the file
//
// Deprecated.
func File(file, prefix string) bool {
	_ = "STUB: not implemented"
	// special case for current directory completion
	return false
}
