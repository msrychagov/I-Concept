// Package xlsx writes a simple Excel workbook (Office Open XML) with the
// standard library only: text and number cells, a bold header row that stays
// on screen, a filter on the header and set column widths.
package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Sheet is one sheet. A cell is a string, a number (float64, int) or nil.
type Sheet struct {
	Name   string
	Header []string
	Rows   [][]any
}

// Write writes the workbook with the sheets in order.
func Write(w io.Writer, sheets []Sheet) error {
	if len(sheets) == 0 {
		return fmt.Errorf("xlsx: no sheets")
	}
	z := zip.NewWriter(w)
	file := func(name, body string) error {
		f, err := z.Create(name)
		if err != nil {
			return err
		}
		_, err = io.WriteString(f, body)
		return err
	}
	var types, sheetsXML, rels strings.Builder
	used := map[string]bool{}
	for n, sheet := range sheets {
		id := n + 1
		fmt.Fprintf(&types, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, id)
		fmt.Fprintf(&sheetsXML, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, escape(sheetName(sheet.Name, id, used)), id, id)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, id, id)
		if err := file(fmt.Sprintf("xl/worksheets/sheet%d.xml", id), worksheet(sheet)); err != nil {
			return err
		}
	}
	styles := len(sheets) + 1
	fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`, styles)
	parts := []struct{ name, body string }{
		{"[Content_Types].xml", header + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` + types.String() + `</Types>`},
		{"_rels/.rels", header + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", header + `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>` + sheetsXML.String() + `</sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", header + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + rels.String() + `</Relationships>`},
		{"xl/styles.xml", header + stylesXML},
	}
	for _, part := range parts {
		if err := file(part.name, part.body); err != nil {
			return err
		}
	}
	return z.Close()
}

const header = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"

// Style 1 — the bold wrapped header, style 2 — numbers with up to two decimals.
const stylesXML = `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><numFmts count="1"><numFmt numFmtId="164" formatCode="0.##"/></numFmts><fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts><fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill><fill><patternFill patternType="solid"><fgColor rgb="FFE8EDE6"/><bgColor indexed="64"/></patternFill></fill></fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="3"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="0" fontId="1" fillId="2" borderId="0" xfId="0" applyFont="1" applyFill="1" applyAlignment="1"><alignment wrapText="1" vertical="top"/></xf><xf numFmtId="164" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/></cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`

func worksheet(sheet Sheet) string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)
	width := len(sheet.Header)
	for _, row := range sheet.Rows {
		width = max(width, len(row))
	}
	if len(sheet.Rows) > 0 {
		// The header and the column of names stay on screen while scrolling.
		b.WriteString(`<sheetViews><sheetView workbookViewId="0"><pane xSplit="1" ySplit="1" topLeftCell="B2" activePane="bottomRight" state="frozen"/></sheetView></sheetViews>`)
	}
	if width > 0 {
		b.WriteString(`<cols>`)
		for n := 1; n <= width; n++ {
			fmt.Fprintf(&b, `<col min="%d" max="%d" width="%s" customWidth="1"/>`, n, n, columnWidth(sheet, n-1))
		}
		b.WriteString(`</cols>`)
	}
	b.WriteString(`<sheetData>`)
	if len(sheet.Header) > 0 {
		b.WriteString(`<row r="1">`)
		for n, text := range sheet.Header {
			fmt.Fprintf(&b, `<c r="%s1" t="inlineStr" s="1"><is><t xml:space="preserve">%s</t></is></c>`, column(n), escape(text))
		}
		b.WriteString(`</row>`)
	}
	for r, row := range sheet.Rows {
		line := r + 2
		fmt.Fprintf(&b, `<row r="%d">`, line)
		for n, value := range row {
			ref := column(n) + strconv.Itoa(line)
			switch v := value.(type) {
			case nil:
			case string:
				if v != "" {
					fmt.Fprintf(&b, `<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, escape(v))
				}
			case float64:
				if !math.IsNaN(v) && !math.IsInf(v, 0) {
					fmt.Fprintf(&b, `<c r="%s" s="2"><v>%s</v></c>`, ref, strconv.FormatFloat(v, 'f', -1, 64))
				}
			case int:
				fmt.Fprintf(&b, `<c r="%s" s="2"><v>%d</v></c>`, ref, v)
			default:
				fmt.Fprintf(&b, `<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, escape(fmt.Sprint(v)))
			}
		}
		b.WriteString(`</row>`)
	}
	b.WriteString(`</sheetData>`)
	if len(sheet.Header) > 0 {
		fmt.Fprintf(&b, `<autoFilter ref="A1:%s%d"/>`, column(len(sheet.Header)-1), len(sheet.Rows)+1)
	}
	b.WriteString(`</worksheet>`)
	return b.String()
}

// columnWidth fits the longest value of the column; long headers wrap instead.
func columnWidth(sheet Sheet, n int) string {
	longest := 8
	for _, row := range sheet.Rows {
		if n < len(row) {
			if text, ok := row[n].(string); ok {
				longest = max(longest, utf8.RuneCountInString(text))
			}
		}
	}
	if n < len(sheet.Header) {
		longest = max(longest, min(utf8.RuneCountInString(sheet.Header[n]), 18))
	}
	return strconv.Itoa(min(longest+2, 48))
}

// column is the letter name of a zero-based column: 0 — A, 26 — AA.
func column(n int) string {
	name := ""
	for n++; n > 0; n = (n - 1) / 26 {
		name = string(rune('A'+(n-1)%26)) + name
	}
	return name
}

// sheetName is a name Excel accepts: up to 31 characters, without []:*?/\, unique.
func sheetName(name string, id int, used map[string]bool) string {
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`[]:*?/\`, r) {
			return ' '
		}
		return r
	}, strings.TrimSpace(name))
	if runes := []rune(name); len(runes) > 31 {
		name = string(runes[:31])
	}
	if name == "" || used[strings.ToLower(name)] {
		name = "Лист " + strconv.Itoa(id)
	}
	used[strings.ToLower(name)] = true
	return name
}

// escape escapes the text for XML and drops the characters XML does not allow.
func escape(text string) string {
	text = strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' || r >= 0x20 && r != 0xFFFE && r != 0xFFFF && (r < 0xD800 || r > 0xDFFF) {
			return r
		}
		return -1
	}, text)
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(text))
	return b.String()
}
