package tools

import "strings"

// normalizeNewLines converts CRLF line endings to LF, so the splitting
// helpers work with input files saved on any platform.
func normalizeNewLines(in string) string {
	return strings.ReplaceAll(in, "\r\n", "\n")
}

func SplitNewLines(in string) []string {
	return strings.Split(normalizeNewLines(in), "\n")
}

func SplitSeparatedLines(in string) []string {
	return strings.Split(normalizeNewLines(in), "\n\n")
}
