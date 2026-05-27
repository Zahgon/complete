package main

import (
	"github.com/posener/complete"
)

// predictPackages completes packages in the directory pointed by a.Last
// and packages that are one level below that package.
func predictPackages(a complete.Args) (prediction []string) { _ = "STUB: not implemented"; return nil }

// if only one prediction, predict files within this prediction,
// for example, if the user entered 'pk' and we have a package named 'pkg',
// which is the only package prefixed with 'pk', we will automatically go one
// level deeper and give the user the 'pkg' and all the nested packages within
// that package.

func predictLocalAndSystem(a complete.Args) []string { _ = "STUB: not implemented"; return nil }

// System directories are not actual file names, for example: 'github.com/posener/complete' could
// be the argument, but the actual filename is in $GOPATH/src/github.com/posener/complete'. this
// is the reason to use the PredictSet and not the PredictDirs in this case.

// listPackages looks in current pointed dir and in all it's direct sub-packages
// and return a list of paths to go packages.
func listPackages(dir string) (directories []string) {
	_ = "STUB: not implemented"
	// add subdirectories
	return nil
}

// build paths array

// import packages according to given paths

func systemDirs(dir string) (directories []string) {
	_ = "STUB: not implemented"
	// get all paths from GOPATH environment variable and use their src directory
	return nil
}

// normalize the directory to be an actual directory since it could be with an additional
// characters after the last '/'.

// path does not exists

// add the base path as one of the completion options

// add all nested directories of the base path
// go supports only packages and not go files within the GOPATH

func findGopath() []string { _ = "STUB: not implemented"; return nil }

// By convention
// See rationale at https://github.com/golang/go/issues/17262
