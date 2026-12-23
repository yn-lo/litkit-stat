package plot

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"html"
	"math"
	"strings"

	"git.sr.ht/~sbinet/gg"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

const markText = "text"

type mark struct {
	kind, text, stroke, fill string
	x, y, u, v, size         float64
}

func (p *Plot) text(x, y float64, s string, size, anchor float64) {
	p.marks = append(p.marks, mark{kind: markText, x: x, y: y, u: anchor, text: s, size: size, fill: ink})
}
func (p *Plot) line(x, y, x2, y2 float64, color string, width float64) {
	p.marks = append(p.marks, mark{kind: line, x: x, y: y, u: x2, v: y2, stroke: color, size: width})
}
func (p *Plot) rect(x, y, w, h float64, stroke, fill string) {
	p.marks = append(p.marks, mark{kind: "rect", x: x, y: y, u: w, v: h, stroke: stroke, fill: fill, size: 1})
}
func (p *Plot) circle(x, y, r float64, stroke, fill string) {
	p.marks = append(p.marks, mark{kind: "circle", x: x, y: y, u: r, stroke: stroke, fill: fill, size: 0.8})
}

// ponytail: 同一水平线只有少数组名/刻度；超长标签直接报错，密集图后续采用分行排版。
func (p Plot) checkLayout() error {
	type span struct{ lo, hi float64 }
	lines := map[float64][]span{}
	for _, m := range p.marks {
		for _, v := range []float64{m.x, m.y, m.u, m.v} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("图形超出可计算的坐标范围")
			}
		}
		if m.kind != markText {
			continue
		}
		w := 0.0
		for _, r := range m.text {
			if r < 32 {
				return fmt.Errorf("图形标签含控制字符")
			}
			if r < 128 {
				w += 0.56 * m.size
			} else {
				w += m.size
			}
		}
		lo, hi := m.x-w*m.u, m.x+w*(1-m.u)
		if lo < 0 || hi > p.w {
			return fmt.Errorf("标签 %q 过长，请加宽图形或缩短标签", m.text)
		}
		for _, s := range lines[m.y] {
			if lo < s.hi+2 && hi > s.lo-2 {
				return fmt.Errorf("标签 %q 重叠，请调整图宽或分组", m.text)
			}
		}
		lines[m.y] = append(lines[m.y], span{lo, hi})
	}
	return nil
}

// SVG 返回带物理尺寸和可编辑矢量文字的 SVG 文档。
func (p Plot) SVG() []byte {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%gmm" height="%gmm" viewBox="0 0 %.4f %.4f" role="img"><title>%s</title><rect width="100%%" height="100%%" fill="white"/><g font-family="Arial, Microsoft YaHei, Noto Sans CJK SC, sans-serif">`, p.spec.WidthMM, p.spec.HeightMM, p.w, p.h, html.EscapeString(p.spec.Title))
	for _, m := range p.marks {
		switch m.kind {
		case markText:
			anchor := "start"
			switch m.u {
			case 0.5:
				anchor = "middle"
			case 1:
				anchor = "end"
			}
			fmt.Fprintf(&b, `<text x="%.3f" y="%.3f" font-size="%g" text-anchor="%s" fill="%s">%s</text>`, m.x, m.y+m.size*0.33, m.size, anchor, m.fill, html.EscapeString(m.text))
		case line:
			fmt.Fprintf(&b, `<line x1="%.3f" y1="%.3f" x2="%.3f" y2="%.3f" stroke="%s" stroke-width="%g"/>`, m.x, m.y, m.u, m.v, m.stroke, m.size)
		case "rect":
			fmt.Fprintf(&b, `<rect x="%.3f" y="%.3f" width="%.3f" height="%.3f" stroke="%s" fill="%s"/>`, m.x, m.y, m.u, m.v, m.stroke, m.fill)
		case "circle":
			fmt.Fprintf(&b, `<circle cx="%.3f" cy="%.3f" r="%g" stroke="%s" stroke-width="%g" fill="%s"/>`, m.x, m.y, m.u, m.stroke, m.size, m.fill)
		}
	}
	b.WriteString("</g></svg>")
	return []byte(b.String())
}

// PNG 接收 TTF/OTF/TTC 字节。未传入时使用 Go Regular，缺字拒绝静默替换。
func (p Plot) PNG(fontData []byte) ([]byte, error) {
	if len(fontData) == 0 {
		fontData = goregular.TTF
	}
	fonts, err := opentype.ParseCollection(fontData)
	if err != nil {
		return nil, err
	}
	faceData, err := fonts.Font(0)
	if err != nil {
		return nil, err
	}
	k := float64(p.spec.DPI) / 72
	w, h := int(math.Round(p.w*k)), int(math.Round(p.h*k))
	if w <= 0 || h <= 0 || w*h > 32000000 {
		return nil, fmt.Errorf("PNG 尺寸超出范围，请降低 DPI 或图幅")
	}
	dc := gg.NewContext(w, h)
	dc.SetHexColor(white)
	dc.Clear()
	faces := map[float64]font.Face{}
	for _, m := range p.marks {
		if m.kind == markText {
			face := faces[m.size]
			if face == nil {
				face, err = opentype.NewFace(faceData, &opentype.FaceOptions{Size: m.size, DPI: float64(p.spec.DPI)})
				if err != nil {
					return nil, err
				}
				faces[m.size] = face
				defer func(f font.Face) { _ = f.Close() }(face)
			}
			for _, r := range m.text {
				if _, ok := face.GlyphAdvance(r); !ok {
					return nil, fmt.Errorf("字体缺少 %q，请用 --font 指定字体", r)
				}
			}
			dc.SetFontFace(face)
			dc.SetHexColor(m.fill)
			dc.DrawStringAnchored(m.text, m.x*k, (m.y+0.33*m.size)*k, m.u, 0)
			continue
		}
		stroke(dc, m, k)
	}
	var buf bytes.Buffer
	if err := dc.EncodePNG(&buf); err != nil {
		return nil, err
	}
	return resolution(buf.Bytes(), p.spec.DPI), nil
}

func stroke(dc *gg.Context, m mark, k float64) {
	switch m.kind {
	case line:
		dc.DrawLine(m.x*k, m.y*k, m.u*k, m.v*k)
	case "rect":
		dc.DrawRectangle(m.x*k, m.y*k, m.u*k, m.v*k)
	case "circle":
		dc.DrawCircle(m.x*k, m.y*k, m.u*k)
	}
	if m.fill != "" {
		dc.SetHexColor(m.fill)
		dc.FillPreserve()
	}
	dc.SetHexColor(m.stroke)
	dc.SetLineWidth(m.size * k)
	dc.Stroke()
}

// Go PNG 编码器不写分辨率。IHDR 后以 pHYs 保存每米像素数，便于 Word 按尺寸插入。
func resolution(data []byte, dpi int) []byte {
	chunk := make([]byte, 21)
	binary.BigEndian.PutUint32(chunk, 9)
	copy(chunk[4:], "pHYs")
	ppm := uint32(math.Round(float64(dpi) / 0.0254))
	binary.BigEndian.PutUint32(chunk[8:], ppm)
	binary.BigEndian.PutUint32(chunk[12:], ppm)
	chunk[16] = 1
	binary.BigEndian.PutUint32(chunk[17:], crc32.ChecksumIEEE(chunk[4:17]))
	return bytes.Join([][]byte{data[:33], chunk, data[33:]}, nil)
}
