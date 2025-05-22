// Package testkit holds what the tests of every package share: comparing numbers with a
// tolerance, and writing a file for a test to read.
package testkit

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

// Within is true when a and b differ by no more than tol.
func Within(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// Close is true when a and b agree to within a billionth.
func Close(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// Must is for values a test knows are good: a bad one fails it by panicking.
func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// WriteFile writes text to a file of the given name in a folder of the test's own and
// returns its path.
func WriteFile(t testing.TB, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
