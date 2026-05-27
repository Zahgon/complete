package main

import (
	"regexp"

	"github.com/posener/complete"
)

var (
	predictBenchmark = funcPredict(regexp.MustCompile("^Benchmark"))
	predictTest      = funcPredict(regexp.MustCompile("^(Test|Example)"))
)

// predictTest predict test names.
// it searches in the current directory for all the go test files
// and then all the relevant function names.
// for test names use prefix of 'Test' or 'Example', and for benchmark
// test names use 'Benchmark'
func funcPredict(funcRegexp *regexp.Regexp) complete.Predictor {
	_ = "STUB: not implemented"
	return *new(complete.Predictor)
}

// get all test names in current directory
func funcNames(funcRegexp *regexp.Regexp) (tests []string) { _ = "STUB: not implemented"; return nil }

// if not a test file, skip

// inspect test file and append all the test names
