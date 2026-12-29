package asciidoc

import (
	"regexp"
	"strings"
)

var verbatimFence = regexp.MustCompile(`^(-{4,}|\.{4,}|\+{4,}|/{4,})$`)

type blockState struct {
	fence string
}

// markup advances one line. Inside a verbatim block only the exact opening
// fence can end it, so shorter fences in source examples are ordinary text.
func (s *blockState) markup(raw string) (string, bool) {
	line := strings.TrimSuffix(raw, "\r")
	delimiter := strings.TrimRight(line, " \t")
	if s.fence != "" {
		if delimiter == s.fence {
			s.fence = ""
		}
		return "", false
	}
	if verbatimFence.MatchString(delimiter) {
		s.fence = delimiter
		return "", false
	}
	if strings.HasPrefix(line, "//") {
		return "", false
	}
	return line, true
}

// MarkupLineAt returns the zero-based line if it contains parseable AsciiDoc.
// Comments, verbatim blocks and out-of-range positions return false.
func MarkupLineAt(content string, number uint32) (string, bool) {
	var state blockState
	for raw := range strings.SplitSeq(content, "\n") {
		line, ok := state.markup(raw)
		if number == 0 {
			return line, ok
		}
		number--
	}
	return "", false
}
