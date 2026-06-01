//go:build !linux

package scanner

func newLinuxScanner() Scanner {
	return newUnsupportedScanner()
}
