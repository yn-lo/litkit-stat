package table

import (
	"archive/zip"
	"bytes"
	"fmt"
	"html"
	"strings"
)

// HTML 输出可直接复制的三线表。样式内联，以便粘贴进富文本编辑器。
func (t Table) HTML() []byte {
	var b strings.Builder
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8"><title>` + html.EscapeString(t.Title) + `</title></head><body style="margin:2rem auto;padding:0 1em;max-width:70em;color:#172333;font:11pt/1.55 'Times New Roman','SimSun',serif">`)
	b.WriteString(`<table style="width:100%;border-collapse:collapse;border-top:1.5pt solid;border-bottom:1.5pt solid;font:inherit"><caption style="font-weight:bold;margin-bottom:10pt">` + html.EscapeString(t.Title) + `</caption><thead>`)
	for _, r := range t.grid() {
		if r.bodyStart {
			b.WriteString("</thead><tbody>")
		}
		b.WriteString("<tr>")
		for _, cell := range r.cells {
			tag, align := "td", "right"
			if r.heading {
				tag = "th"
				align = "center"
			}
			if cell.first {
				align = "left"
			}
			style := "padding:5pt 7pt;text-align:" + align
			if cell.indent {
				style += ";padding-left:21pt"
			}
			if r.rule {
				style += ";border-bottom:0.75pt solid"
			}
			fmt.Fprintf(&b, `<%s colspan="%d" style="%s">%s</%s>`, tag, cell.span, style, html.EscapeString(cell.text), tag)
		}
		b.WriteString("</tr>")
	}
	b.WriteString("</tbody></table>")
	for _, note := range t.Notes {
		b.WriteString(`<p style="font-size:10pt;margin:3pt 0">` + html.EscapeString(note) + "</p>")
	}
	b.WriteString("</body></html>")
	return []byte(b.String())
}

type gridCell struct {
	text          string
	span          int
	first, indent bool
}

type gridRow struct {
	cells                    []gridCell
	heading, rule, bodyStart bool
}

func (t Table) grid() []gridRow {
	var rows []gridRow
	if t.BandSize > 1 {
		band := gridRow{heading: true}
		for i := 0; i < len(t.Headers); {
			c := gridCell{span: 1}
			if i == t.BandStart {
				c.text = t.BandTitle
				c.span = t.BandSize
			}
			band.cells = append(band.cells, c)
			i += c.span
		}
		rows = append(rows, band)
	}
	head := gridRow{heading: true, rule: true}
	for i, h := range t.Headers {
		head.cells = append(head.cells, gridCell{text: h, span: 1, first: i == 0})
	}
	rows = append(rows, head)
	for i, r := range t.Rows {
		row := gridRow{bodyStart: i == 0, cells: []gridCell{{text: r.Label, span: 1, first: true, indent: r.Detail}}}
		for _, value := range r.Cells {
			row.cells = append(row.cells, gridCell{text: value, span: 1})
		}
		rows = append(rows, row)
	}
	return rows
}

const wordNS = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"

func paragraph(text, align string, bold, indent bool, size int) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<w:p><w:pPr><w:spacing w:before="55" w:after="55"/>`)
	if indent {
		b.WriteString(`<w:ind w:left="300"/>`)
	}
	fmt.Fprintf(&b, `<w:jc w:val="%s"/></w:pPr><w:r><w:rPr><w:rFonts w:ascii="Times New Roman" w:hAnsi="Times New Roman" w:eastAsia="宋体"/>`, align)
	if bold {
		b.WriteString("<w:b/>")
	}
	fmt.Fprintf(&b, `<w:sz w:val="%d"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r></w:p>`, size, html.EscapeString(text))
	return b.String()
}

func (t Table) document() string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="` + wordNS + `"><w:body>`)
	b.WriteString(paragraph(t.Title, "center", true, false, 24))
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="5000" w:type="pct"/><w:tblBorders><w:top w:val="single" w:sz="12"/><w:left w:val="nil"/><w:bottom w:val="single" w:sz="12"/><w:right w:val="nil"/><w:insideH w:val="nil"/><w:insideV w:val="nil"/></w:tblBorders></w:tblPr><w:tblGrid>`)
	width, height := 11906, 16838
	if len(t.Headers) > 6 {
		width, height = height, width
	}
	for range t.Headers {
		fmt.Fprintf(&b, `<w:gridCol w:w="%d"/>`, (width-2400)/len(t.Headers))
	}
	b.WriteString("</w:tblGrid>")
	for _, r := range t.grid() {
		b.WriteString("<w:tr><w:trPr><w:cantSplit/>")
		if r.heading {
			b.WriteString("<w:tblHeader/>")
		}
		b.WriteString("</w:trPr>")
		for _, c := range r.cells {
			b.WriteString("<w:tc><w:tcPr>")
			if c.span > 1 {
				fmt.Fprintf(&b, `<w:gridSpan w:val="%d"/>`, c.span)
			}
			if r.rule {
				b.WriteString(`<w:tcBorders><w:bottom w:val="single" w:sz="6"/></w:tcBorders>`)
			}
			b.WriteString("</w:tcPr>")
			align := "right"
			if r.heading {
				align = "center"
			}
			if c.first {
				align = "left"
			}
			b.WriteString(paragraph(c.text, align, r.heading, c.indent, 20))
			b.WriteString("</w:tc>")
		}
		b.WriteString("</w:tr>")
	}
	b.WriteString("</w:tbl>")
	for _, note := range t.Notes {
		b.WriteString(paragraph(note, "left", false, false, 18))
	}
	orientation := "portrait"
	if width > height {
		orientation = "landscape"
	}
	fmt.Fprintf(&b, `<w:sectPr><w:pgSz w:w="%d" w:h="%d" w:orient="%s"/><w:pgMar w:top="1200" w:right="1200" w:bottom="1200" w:left="1200" w:header="480" w:footer="480" w:gutter="0"/></w:sectPr></w:body></w:document>`, width, height, orientation)
	return b.String()
}

// DOCX 使用原生 Word 表格，合并列标题，重复表头，保留可编辑文本。
func (t Table) DOCX() ([]byte, error) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, part := range []struct{ name, body string }{
		{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`},
		{"_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`},
		{"word/document.xml", t.document()},
	} {
		f, err := z.Create(part.name)
		if err != nil {
			return nil, err
		}
		if _, err = f.Write([]byte(part.body)); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
