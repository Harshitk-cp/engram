package ingest

import (
	"archive/zip"
	"bytes"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

func TestChunk_EmptyAndWhitespace(t *testing.T) {
	if got := Chunk("", 100); got != nil {
		t.Fatalf("empty text: want nil, got %v", got)
	}
	if got := Chunk("   \n\n  \t ", 100); len(got) != 0 {
		t.Fatalf("whitespace-only: want 0 chunks, got %d", len(got))
	}
}

func TestChunk_ShortStaysSingle(t *testing.T) {
	got := Chunk("a single short paragraph", 100)
	if len(got) != 1 || got[0] != "a single short paragraph" {
		t.Fatalf("want one verbatim chunk, got %v", got)
	}
}

func TestChunk_PacksParagraphsUnderMax(t *testing.T) {
	// Each paragraph is 5 runes; with maxRunes=6, no two fit together (5+5+2>6),
	// so every paragraph becomes its own chunk.
	got := Chunk("11111\n\n22222\n\n33333", 6)
	want := []string{"11111", "22222", "33333"}
	if len(got) != len(want) {
		t.Fatalf("want %d chunks, got %d (%v)", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("chunk %d: want %q, got %q", i, want[i], got[i])
		}
		if utf8.RuneCountInString(got[i]) > 6 {
			t.Errorf("chunk %d exceeds max runes: %q", i, got[i])
		}
	}
}

func TestChunk_HardSplitsOversizedParagraph(t *testing.T) {
	// One 10-rune paragraph, no whitespace, maxRunes=4 → cut into 4/4/2.
	got := Chunk("abcdefghij", 4)
	want := []string{"abcd", "efgh", "ij"}
	if len(got) != len(want) {
		t.Fatalf("want %d chunks, got %d (%v)", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("chunk %d: want %q, got %q", i, want[i], got[i])
		}
	}
}

func TestChunk_DefaultSizeWhenZero(t *testing.T) {
	if got := Chunk("short", 0); len(got) != 1 {
		t.Fatalf("maxRunes=0 should use default and keep short text one chunk, got %v", got)
	}
}

func TestChunk_CountsRunesNotBytes(t *testing.T) {
	// "ééééé" is 5 runes but 10 bytes. With maxRunes=5 it must stay a single
	// chunk; a byte-based chunker would wrongly split it.
	got := Chunk("ééééé", 5)
	if len(got) != 1 || got[0] != "ééééé" {
		t.Fatalf("rune counting failed: got %v", got)
	}
}

func TestExtract_TextAndMarkdown(t *testing.T) {
	for _, name := range []string{"notes.txt", "notes.md", "NOTES.MARKDOWN", "plain"} {
		in := "# Heading\n\nbody text"
		out, err := Extract(name, []byte(in))
		if err != nil {
			t.Fatalf("%s: unexpected error %v", name, err)
		}
		if out != in {
			t.Errorf("%s: want raw passthrough, got %q", name, out)
		}
	}
}

func TestExtract_Unsupported(t *testing.T) {
	_, err := Extract("virus.exe", []byte("MZ"))
	if !errors.Is(err, ErrUnsupported) {
		t.Fatalf("want ErrUnsupported, got %v", err)
	}
}

func TestExtract_DOCX(t *testing.T) {
	data := makeDocx(t, "Hello world", "Second paragraph")
	out, err := Extract("doc.docx", data)
	if err != nil {
		t.Fatalf("docx extract error: %v", err)
	}
	if !strings.Contains(out, "Hello world") || !strings.Contains(out, "Second paragraph") {
		t.Fatalf("docx text not extracted, got %q", out)
	}
}

func TestExtract_XLSX(t *testing.T) {
	f := excelize.NewFile()
	_ = f.SetCellValue("Sheet1", "A1", "Metric")
	_ = f.SetCellValue("Sheet1", "B1", "Value")
	_ = f.SetCellValue("Sheet1", "A2", "Revenue")
	_ = f.SetCellValue("Sheet1", "B2", 4200)
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatalf("build xlsx: %v", err)
	}
	out, err := Extract("book.xlsx", buf.Bytes())
	if err != nil {
		t.Fatalf("xlsx extract error: %v", err)
	}
	for _, want := range []string{"Sheet1", "Revenue", "4200", "Metric"} {
		if !strings.Contains(out, want) {
			t.Errorf("xlsx text missing %q; got %q", want, out)
		}
	}
}

func TestExtract_PDFGarbageDoesNotPanic(t *testing.T) {
	// The underlying PDF lib can panic on malformed input; extractPDF recovers and
	// returns an error. This test fails (via panic) if the guard regresses.
	if _, err := Extract("bad.pdf", []byte("not a pdf at all")); err == nil {
		t.Fatalf("expected an error for a non-PDF, got nil")
	}
}

func TestSupported(t *testing.T) {
	got := strings.Join(Supported(), ",")
	for _, ext := range []string{".pdf", ".docx", ".xlsx", ".md", ".txt"} {
		if !strings.Contains(got, ext) {
			t.Errorf("Supported() missing %s", ext)
		}
	}
}

// makeDocx builds a minimal .docx (a zip with word/document.xml) whose body
// contains one <w:p> per paragraph.
func makeDocx(t *testing.T, paras ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, err := zw.Create("word/document.xml")
	if err != nil {
		t.Fatalf("zip create: %v", err)
	}
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	for _, p := range paras {
		sb.WriteString(`<w:p><w:r><w:t>`)
		sb.WriteString(p)
		sb.WriteString(`</w:t></w:r></w:p>`)
	}
	sb.WriteString(`</w:body></w:document>`)
	if _, err := f.Write([]byte(sb.String())); err != nil {
		t.Fatalf("zip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}
