package asciidoc

import (
	"os"
	"strings"
	"testing"

	"github.com/bovinemagnet/asciidoc-antora-ls/pkg/position"
	"go.lsp.dev/protocol"
)

func TestParser_GetHoverInfo_Heading(t *testing.T) {
	parser := NewParser()
	content := "= Main Title\n\nSome content\n\n== Section Heading"

	// Test main title
	info := parser.GetHoverInfo(content, protocol.Position{Line: 0, Character: 0})
	if info == "" {
		t.Error("Expected hover info for main title, got empty string")
	}
	if info != "**Heading Level 1**\n\nMain Title" {
		t.Errorf("Expected heading level 1 info, got: %s", info)
	}

	// Test section heading
	info = parser.GetHoverInfo(content, protocol.Position{Line: 4, Character: 0})
	if info == "" {
		t.Error("Expected hover info for section heading, got empty string")
	}
}

func TestParser_GetHoverInfo_Attribute(t *testing.T) {
	parser := NewParser()
	content := ":toc: left\n:author: John Doe"

	info := parser.GetHoverInfo(content, protocol.Position{Line: 0, Character: 0})
	if info == "" {
		t.Error("Expected hover info for attribute, got empty string")
	}
	if info != "**Document Attribute**\n\nName: `toc`\n\nValue: `left`" {
		t.Errorf("Expected attribute info, got: %s", info)
	}
}

func TestParser_GetCompletions(t *testing.T) {
	parser := NewParser()
	content := ":toc"

	items := parser.GetCompletions(content, protocol.Position{Line: 0, Character: 4})
	if len(items) == 0 {
		t.Error("Expected attribute completions, got none")
	}

	// Check that we have common attributes
	hasAuthor := false
	for _, item := range items {
		if item.Label == "author" {
			hasAuthor = true
			break
		}
	}
	if !hasAuthor {
		t.Error("Expected 'author' in attribute completions")
	}
}

func TestParser_GetDocumentSymbols(t *testing.T) {
	parser := NewParser()
	content := "= Main Title\n\n== Section 1\n\n=== Subsection 1.1\n\n== Section 2"

	symbols := parser.GetDocumentSymbols(content)
	if len(symbols) != 4 {
		t.Errorf("Expected 4 symbols, got %d", len(symbols))
	}

	if symbols[0].Name != "Main Title" {
		t.Errorf("Expected first symbol to be 'Main Title', got '%s'", symbols[0].Name)
	}
}

func TestParser_ListingExample(t *testing.T) {
	data, err := os.ReadFile("testdata/verbatim.adoc")
	if err != nil {
		t.Fatal(err)
	}
	parser := NewParser()
	content := string(data)
	symbols := parser.GetDocumentSymbols(content)
	if len(symbols) != 2 || symbols[0].Name != "Real title" || symbols[1].Name != "Real section" {
		t.Fatalf("unexpected symbols: %v", symbols)
	}
	if got := symbols[1].Range.Start.Line; got != 14 {
		t.Errorf("section line = %d, want 14", got)
	}
	for line := uint32(3); line <= 12; line++ {
		pos := protocol.Position{Line: line, Character: 20}
		if info := parser.GetHoverInfo(content, pos); info != "" {
			t.Errorf("line %d: unexpected hover %q", line, info)
		}
		if items := parser.GetCompletions(content, pos); len(items) != 0 {
			t.Errorf("line %d: got %d completions", line, len(items))
		}
	}
}

func TestParser_BlockContext(t *testing.T) {
	parser := NewParser()
	for _, fence := range []string{"----", "....", "++++", "////"} {
		t.Run(fence, func(t *testing.T) {
			content := fence + " \r\n= Hidden\r\n" + fence + "\r\n= Visible\r\n"
			symbols := parser.GetDocumentSymbols(content)
			if len(symbols) != 1 || symbols[0].Name != "Visible" {
				t.Fatalf("unexpected symbols: %v", symbols)
			}
			if info := parser.GetHoverInfo(content, protocol.Position{Line: 1}); info != "" {
				t.Errorf("unexpected hover %q", info)
			}
		})
	}
	for _, fence := range []string{"====", "****", "____", "--", "|==="} {
		content := strings.Join([]string{fence, "== Inside", fence}, "\n")
		if symbols := parser.GetDocumentSymbols(content); len(symbols) != 1 {
			t.Errorf("%q: expected heading inside block, got %v", fence, symbols)
		}
	}
	content := "= Visible\n----\n= Hidden\n....\n= Still hidden"
	if symbols := parser.GetDocumentSymbols(content); len(symbols) != 1 || symbols[0].Name != "Visible" {
		t.Errorf("unterminated listing: unexpected symbols %v", symbols)
	}
	if info := parser.GetHoverInfo("= Next document", protocol.Position{}); info == "" {
		t.Error("unterminated listing affected the next document")
	}
}

func TestParser_CommentAndLineBoundaries(t *testing.T) {
	parser := NewParser()
	content := "// include::sample.adoc[]\n---- with text\n= Visible"
	if items := parser.GetCompletions(content, protocol.Position{Character: 20}); len(items) != 0 {
		t.Errorf("got completions inside a comment: %v", items)
	}
	if info := parser.GetHoverInfo(content, protocol.Position{Line: 2}); info == "" {
		t.Error("text after dashes incorrectly opened a listing")
	}
	if _, ok := MarkupLineAt(content, 3); ok {
		t.Error("out-of-range line reported as markup")
	}
}

func TestParser_GetCompletions_BlockDelimiters(t *testing.T) {
	parser := NewParser()
	content := ""

	items := parser.GetCompletions(content, protocol.Position{Line: 0, Character: 0})
	if len(items) == 0 {
		t.Error("Expected block delimiter completions, got none")
	}
}

func TestParser_GetCompletions_PositionEncoding(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		encoding  position.Encoding
		character uint32
	}{
		{name: "UTF-16 Latin", content: "é xref:", encoding: position.UTF16, character: 7},
		{name: "UTF-16 CJK", content: "界 xref:", encoding: position.UTF16, character: 7},
		{name: "UTF-16 astral", content: "😀 xref:", encoding: position.UTF16, character: 8},
		{name: "UTF-8 Latin", content: "é xref:", encoding: position.UTF8, character: 8},
		{name: "out of range", content: "é xref:", encoding: position.UTF16, character: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewParser()
			parser.SetPositionEncoding(tt.encoding)

			items := parser.GetCompletions(tt.content, protocol.Position{Character: tt.character})
			if !hasCompletion(items, "xref") {
				t.Errorf("expected xref completion for %q at character %d", tt.content, tt.character)
			}
		})
	}
}

func TestParser_GetDocumentSymbols_PositionEncoding(t *testing.T) {
	parser := NewParser()
	parser.SetPositionEncoding(position.UTF16)

	symbols := parser.GetDocumentSymbols("= Hé😀")
	if len(symbols) != 1 {
		t.Fatalf("expected one symbol, got %d", len(symbols))
	}
	if got := symbols[0].Range.End.Character; got != 6 {
		t.Errorf("UTF-16 range end = %d, want 6", got)
	}

	parser.SetPositionEncoding(position.UTF8)
	symbols = parser.GetDocumentSymbols("= Hé😀")
	if got := symbols[0].Range.End.Character; got != 9 {
		t.Errorf("UTF-8 range end = %d, want 9", got)
	}
}

func hasCompletion(items []protocol.CompletionItem, label string) bool {
	for _, item := range items {
		if item.Label == label {
			return true
		}
	}
	return false
}
