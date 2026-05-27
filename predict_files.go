package complete

// PredictDirs will search for directories in the given started to be typed
// path, if no path was started to be typed, it will complete to directories
// in the current working directory.
func PredictDirs(pattern string) Predictor { _ = "STUB: not implemented"; return *new(Predictor) }

// PredictFiles will search for files matching the given pattern in the started to
// be typed path, if no path was started to be typed, it will complete to files that
// match the pattern in the current working directory.
// To match any file, use "*" as pattern. To match go files use "*.go", and so on.
func PredictFiles(pattern string) Predictor { _ = "STUB: not implemented"; return *new(Predictor) }

func files(pattern string, allowFiles bool) PredictFunc {
	_ = "STUB: not implemented"

	// search for files according to arguments,
	// if only one directory has matched the result, search recursively into
	// this directory to give more results.
	return *new(PredictFunc)
}

// if the number of prediction is not 1, we either have many results or
// have no results, so we return it.

// only try deeper, if the one item is a directory

func predictFiles(a Args, pattern string, allowFiles bool) []string {
	_ = "STUB: not implemented"
	return nil
}

// add dir if match

// directory gives the directory of the given partial path
// in case that it is not, we fall back to the current directory.
func directory(path string) string { _ = "STUB: not implemented"; return "" }

// PredictFilesSet predict according to file rules to a given set of file names
func PredictFilesSet(files []string) PredictFunc {
	_ = "STUB: not implemented"
	return *new(PredictFunc)
}

// add all matching files to prediction

// test matching of file to the argument

func listFiles(dir, pattern string, allowFiles bool) []string {
	_ = "STUB: not implemented"
	// set of all file names
	return nil
}

// list files

// list directories

// MatchFile returns true if prefix can match the file
func matchFile(file, prefix string) bool {
	_ = "STUB: not implemented"
	// special case for current directory completion
	return false
}

// fixPathForm changes a file name to a relative name
func fixPathForm(last string, file string) string {
	_ = "STUB: not implemented"
	// get wording directory for relative name
	return ""
}

// if last is absolute, return path as absolute

// fix ./ prefix of path

func fixDirPath(path string) string { _ = "STUB: not implemented"; return "" }
