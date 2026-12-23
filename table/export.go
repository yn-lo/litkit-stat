package table

import (
	"archive/zip"
	"bytes"
	"fmt"
	"html"
	"image/png"
	"math"
	"strings"
)

// HTML 输出可直接复制的三线表。样式内联，以便粘贴进富文本编辑器。
func (t Table) HTML() []byte {
	var b strings.Builder
	fontSize, padding := "11pt", "5pt 7pt"
	if t.Compact {
		fontSize, padding = "9pt", "3pt 4pt"
	}
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8"><title>` + html.EscapeString(t.Title) + `</title></head><body style="margin:2rem auto;padding:0 1em;max-width:70em;color:#172333;font:` + fontSize + `/1.55 'Times New Roman','SimSun',serif">`)
	b.WriteString(`<table style="width:100%;border-collapse:collapse;border-top:1.5pt solid;border-bottom:1.5pt solid;font:inherit"><caption style="font-weight:bold;margin-bottom:10pt">` + html.EscapeString(t.Title) + `</caption><thead>`)
	for _, r := range t.grid() {
		if r.bodyStart {
			b.WriteString("</thead><tbody>")
		}
		style := "break-inside:avoid"
		if r.keep {
			style += ";break-after:avoid"
		}
		b.WriteString(`<tr style="` + style + `">`)
		for _, cell := range r.cells {
			tag, align := "td", "right"
			if r.heading {
				tag = "th"
				align = "center"
			}
			if cell.first {
				align = "left"
			}
			style := "padding:" + padding + ";text-align:" + align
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
	cells                          []gridCell
	heading, rule, bodyStart, keep bool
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
		row := gridRow{keep: !r.Detail && i+1 < len(t.Rows) && t.Rows[i+1].Detail, bodyStart: i == 0, cells: []gridCell{{text: r.Label, span: 1, first: true, indent: r.Detail}}}
		for _, value := range r.Cells {
			row.cells = append(row.cells, gridCell{text: value, span: 1})
		}
		rows = append(rows, row)
	}
	return rows
}

const wordNS = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"

func (t Table) paragraph(text, align string, bold, indent, keep bool, size int) string {
	var b strings.Builder
	b.WriteString("<w:p><w:pPr>")
	if keep {
		b.WriteString("<w:keepNext/>")
	}
	spacing := 55
	if t.Compact {
		spacing = 24
		size -= 2
	}
	fmt.Fprintf(&b, `<w:spacing w:before="%d" w:after="%d"/>`, spacing, spacing)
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

func (t Table) page() (int, int) {
	if len(t.Headers) > 6 {
		return 16838, 11906
	}
	return 11906, 16838
}

func (t Table) document(drawing string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="` + wordNS + `"><w:body>`)
	b.WriteString(t.paragraph(t.Title, "center", true, false, true, 24))
	b.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="5000" w:type="pct"/><w:tblBorders><w:top w:val="single" w:sz="12"/><w:left w:val="nil"/><w:bottom w:val="single" w:sz="12"/><w:right w:val="nil"/><w:insideH w:val="nil"/><w:insideV w:val="nil"/></w:tblBorders></w:tblPr><w:tblGrid>`)
	width, height := t.page()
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
			b.WriteString(t.paragraph(c.text, align, r.heading, c.indent, r.keep, 20))
			b.WriteString("</w:tc>")
		}
		b.WriteString("</w:tr>")
	}
	b.WriteString("</w:tbl>")
	for _, note := range t.Notes {
		b.WriteString(t.paragraph(note, "left", false, false, false, 18))
	}
	b.WriteString(drawing)
	orientation := "portrait"
	if width > height {
		orientation = "landscape"
	}
	fmt.Fprintf(&b, `<w:sectPr><w:pgSz w:w="%d" w:h="%d" w:orient="%s"/><w:pgMar w:top="1200" w:right="1200" w:bottom="1200" w:left="1200" w:header="480" w:footer="480" w:gutter="0"/></w:sectPr></w:body></w:document>`, width, height, orientation)
	return b.String()
}

// DOCX 使用原生 Word 表格，合并列标题，重复表头，保留可编辑文本。
func (t Table) DOCX() ([]byte, error) {
	return t.pack("", nil)
}

// DOCXWithPNG 将图片按指定毫米尺寸置于表注之后，超出版心则拒绝缩放。
func (t Table) DOCXWithPNG(data []byte, width, height float64, alt string) ([]byte, error) {
	w, h := t.page()
	if !(width > 0 && height > 0 && width <= float64(w-2400)*25.4/1440 && height <= float64(h-2600)*25.4/1440) {
		return nil, fmt.Errorf("图形超出 Word 版心，请缩小图幅")
	}
	if _, err := png.DecodeConfig(bytes.NewReader(data)); err != nil {
		return nil, err
	}
	cx, cy := int(math.Round(width*36000)), int(math.Round(height*36000))
	drawing := fmt.Sprintf(`<w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:drawing>
 <wp:inline xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
 <wp:extent cx="%d" cy="%d"/><wp:docPr id="1" name="Figure" descr="%s"/>
 <a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic>
 <pic:nvPicPr><pic:cNvPr id="0" name="figure.png"/><pic:cNvPicPr/></pic:nvPicPr>
 <pic:blipFill><a:blip r:embed="rId1"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>
 <pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr>
 </pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`, cx, cy, html.EscapeString(alt), cx, cy)
	return t.pack(drawing, data)
}

func (t Table) pack(drawing string, data []byte) ([]byte, error) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	if drawing != "" {
		rel, err := z.Create("word/_rels/document.xml.rels")
		if err != nil {
			return nil, err
		}
		if _, err = rel.Write([]byte(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/figure.png"/></Relationships>`)); err != nil {
			return nil, err
		}
		f, err := z.Create("word/media/figure.png")
		if err != nil {
			return nil, err
		}
		if _, err = f.Write(data); err != nil {
			return nil, err
		}
	}

	for _, part := range []struct{ name, body string }{
		{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="png" ContentType="image/png"/><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`},
		{"_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`},
		{"word/document.xml", t.document(drawing)},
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

// Markdown 输出可供 litkit 手稿引用的表格，渲染值与 Word 共用。
func (t Table) Markdown() []byte {
	var b strings.Builder
	safe := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\\", "\\\\", "|", "\\|", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]", "\x60", "\\\x60")
	row := func(cells []string) {
		b.WriteString("|")
		for _, v := range cells {
			b.WriteString(" " + safe.Replace(v) + " |")
		}
		b.WriteByte('\n')
	}
	b.WriteString("**" + safe.Replace(t.Title) + "**\n\n")
	row(t.Headers)
	b.WriteString("| :--- |" + strings.Repeat(" ---: |", len(t.Headers)-1) + "\n")
	for _, r := range t.Rows {
		label := r.Label
		if r.Detail {
			label = "　" + label
		}
		row(append([]string{label}, r.Cells...))
	}
	for _, note := range t.Notes {
		b.WriteString("\n" + safe.Replace(note) + "\n")
	}
	return []byte(b.String())
}
