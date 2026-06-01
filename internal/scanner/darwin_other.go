//go:build !darwin

package scanner

func newDarwinScanner() Scanner {
	return newUnsupportedScanner()
}
