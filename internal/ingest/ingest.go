// Package ingest turns uploaded documents (PDF, DOCX, XLSX, Markdown, text)
// into plain text and splits that text into coherent chunks suitable for
// storing as memories.
package ingest

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ledongthuc/pdf"
	"github.com/xuri/excelize/v2"
)

// ErrUnsupported is returned when a file's extension is not one we can extract.
var ErrUnsupported = errors.New("unsupported document type")

// DefaultChunkRunes is the target chunk size when the caller passes 0.
const DefaultChunkRunes = 1200

// Supported returns the file extensions Extract can handle.
func Supported() []string {
	return []string{".pdf", ".docx", ".xlsx", ".md", ".markdown", ".txt", ".text"}
}

// Extract pulls plain text out of a document based on its filename extension.
func Extract(filename string, data []byte) (string, error) {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".pdf":
		return extractPDF(data)
	case ".docx":
		return extractDOCX(data)
	case ".xlsx":
		return extractXLSX(data)
	case ".md", ".markdown", ".txt", ".text", "":
		return string(data), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrUnsupported, filepath.Ext(filename))
	}
}

// extractPDF reads text from every page. The underlying library can panic on
// malformed PDFs, so we recover and surface that as a normal error.
func extractPDF(data []byte) (text string, err error) {
	defer func() {
		if r := recover(); r != nil {
			text, err = "", fmt.Errorf("pdf parse failed: %v", r)
		}
	}()
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("read pdf: %w", err)
	}
	tr, err := r.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("extract pdf text: %w", err)
	}
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(tr); err != nil {
		return "", fmt.Errorf("read pdf text: %w", err)
	}
	return buf.String(), nil
}

// extractDOCX reads word/document.xml out of the .docx zip and collects the
// text inside <w:t> runs, inserting newlines on paragraph/break boundaries.
func extractDOCX(data []byte) (string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("read docx: %w", err)
	}
	var body *zip.File
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			body = f
			break
		}
	}
	if body == nil {
		return "", errors.New("docx: word/document.xml not found")
	}
	rc, err := body.Open()
	if err != nil {
		return "", fmt.Errorf("open docx body: %w", err)
	}
	defer func() { _ = rc.Close() }()

	dec := xml.NewDecoder(rc)
	var buf strings.Builder
	inText := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("parse docx xml: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "t":
				inText = true
			case "p", "br":
				buf.WriteByte('\n')
			case "tab":
				buf.WriteByte('\t')
			}
		case xml.EndElement:
			if t.Name.Local == "t" {
				inText = false
			}
		case xml.CharData:
			if inText {
				buf.Write(t)
			}
		}
	}
	return buf.String(), nil
}

// extractXLSX flattens every sheet to rows of pipe-joined cells, prefixed by the
// sheet name so extraction/recall keep the tabular context.
func extractXLSX(data []byte) (string, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("read xlsx: %w", err)
	}
	defer func() { _ = f.Close() }()

	var buf strings.Builder
	for _, sheet := range f.GetSheetList() {
		rows, err := f.GetRows(sheet)
		if err != nil || len(rows) == 0 {
			continue
		}
		buf.WriteString("# ")
		buf.WriteString(sheet)
		buf.WriteByte('\n')
		for _, row := range rows {
			line := strings.TrimSpace(strings.Join(row, " | "))
			if line == "" {
				continue
			}
			buf.WriteString(line)
			buf.WriteByte('\n')
		}
		buf.WriteByte('\n')
	}
	return buf.String(), nil
}

var blankLineRe = regexp.MustCompile(`\n[ \t]*\n+`)

// Chunk splits text into chunks of up to maxRunes runes, preferring paragraph
// boundaries and falling back to whitespace within an oversized paragraph so
// each chunk stays a coherent unit of meaning.
func Chunk(text string, maxRunes int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if maxRunes <= 0 {
		maxRunes = DefaultChunkRunes
	}

	var chunks []string
	var cur strings.Builder
	flush := func() {
		if s := strings.TrimSpace(cur.String()); s != "" {
			chunks = append(chunks, s)
		}
		cur.Reset()
	}

	for _, p := range splitParagraphs(text) {
		if utf8.RuneCountInString(p) > maxRunes {
			flush()
			chunks = append(chunks, hardSplit(p, maxRunes)...)
			continue
		}
		if utf8.RuneCountInString(cur.String())+utf8.RuneCountInString(p)+2 > maxRunes {
			flush()
		}
		if cur.Len() > 0 {
			cur.WriteString("\n\n")
		}
		cur.WriteString(p)
	}
	flush()
	return chunks
}

func splitParagraphs(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var out []string
	for _, p := range blankLineRe.Split(text, -1) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// hardSplit breaks a single oversized paragraph into <=maxRunes-rune pieces,
// preferring to cut on whitespace in the back half of the window.
func hardSplit(s string, maxRunes int) []string {
	runes := []rune(s)
	var out []string
	for len(runes) > 0 {
		n := maxRunes
		if n >= len(runes) {
			out = append(out, strings.TrimSpace(string(runes)))
			break
		}
		for j := n; j > maxRunes/2; j-- {
			if unicode.IsSpace(runes[j-1]) {
				n = j
				break
			}
		}
		if piece := strings.TrimSpace(string(runes[:n])); piece != "" {
			out = append(out, piece)
		}
		runes = runes[n:]
	}
	return out
}
