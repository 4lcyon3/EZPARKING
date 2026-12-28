package manual

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

//go:embed brand.ico
var brandICO []byte

const (
	pageW    = 210.0
	pageH    = 297.0
	marginL  = 20.0
	marginR  = 20.0
	marginT  = 34.0 // el cuerpo empieza lejos de la cabecera a propósito
	marginB  = 30.0 // y se detiene lejos del pie
	contentW = pageW - marginL - marginR
	lineH    = 5.6
)

type rgb struct{ r, g, b int }

var (
	cInk    = rgb{15, 23, 42}
	cBody   = rgb{51, 65, 85}
	cMuted  = rgb{100, 116, 139}
	cFaint  = rgb{148, 163, 184}
	cBrand  = rgb{41, 171, 226} // cian de la marca
	cBrandD = rgb{8, 145, 178}  // cian oscuro, legible sobre claro
	cTint   = rgb{236, 254, 255}
	cRule   = rgb{226, 232, 240}
	cRowAlt = rgb{248, 250, 252}
	cWhite  = rgb{255, 255, 255}
)

func txt(f *fpdf.Fpdf, c rgb)  { f.SetTextColor(c.r, c.g, c.b) }
func fill(f *fpdf.Fpdf, c rgb) { f.SetFillColor(c.r, c.g, c.b) }
func draw(f *fpdf.Fpdf, c rgb) { f.SetDrawColor(c.r, c.g, c.b) }

// Render escribe el manual. Dos pasadas: la primera mide en qué página cae cada
// capítulo para que el índice lleve números reales; la segunda imprime. El
// índice ocupa siempre una página, así la numeración no se desplaza.
func Render(w io.Writer, version, vendor string, at time.Time) error {
	chapters := Content()
	brand := brandPNG()

	first := newRenderer(version, vendor, brand)
	pages, err := first.layout(chapters, version, vendor, at, nil)
	if err != nil {
		return err
	}
	second := newRenderer(version, vendor, brand)
	if _, err := second.layout(chapters, version, vendor, at, pages); err != nil {
		return err
	}
	return second.f.Output(w)
}

type renderer struct {
	f     *fpdf.Fpdf
	tr    func(string) string
	chap  string
	brand []byte
}

func newRenderer(version, vendor string, brand []byte) *renderer {
	f := fpdf.New("P", "mm", "A4", "")
	f.SetMargins(marginL, marginT, marginR)
	f.SetAutoPageBreak(true, marginB)
	f.AliasNbPages("")
	f.SetTitle("ezparking · Manual del administrador", false)
	f.SetAuthor(vendor, false)
	f.SetSubject("Manual de operación y administración de ezparking "+version, false)
	f.SetCreator("ezparking", false)
	f.SetLineWidth(0.2)

	r := &renderer{f: f, brand: brand}
	r.tr = f.UnicodeTranslatorFromDescriptor("cp1252")
	if len(brand) > 0 {
		_ = f.RegisterImageReader("brand", "PNG", bytes.NewReader(brand))
	}
	return r
}

func (r *renderer) layout(chapters []Chapter, version, vendor string, at time.Time, toc map[int]int) (map[int]int, error) {
	pages := make(map[int]int, len(chapters))
	chrome := false

	r.f.SetHeaderFunc(func() {
		if chrome {
			r.header()
		}
	})
	r.f.SetFooterFunc(func() {
		if chrome {
			r.footer(vendor, version)
		}
	})

	chrome = false
	r.cover(version, vendor, at)

	chrome = true
	r.chap = "Contenido"
	r.f.AddPage()
	r.toc(chapters, toc)

	for i, ch := range chapters {
		r.chap = ch.Title
		r.f.AddPage()
		pages[i] = r.f.PageNo()
		r.chapter(i+1, ch)
	}
	return pages, nil
}

// ============ cabecera y pie ============
func (r *renderer) header() {
	f := r.f
	f.SetFont("Helvetica", "B", 9.5)
	txt(f, cBrandD)
	f.SetXY(marginL, 13)
	f.CellFormat(contentW/2, 5, r.tr("ezparking"), "", 0, "L", false, 0, "")
	f.SetFont("Helvetica", "", 8.5)
	txt(f, cMuted)
	f.SetXY(marginL+contentW/2, 13)
	f.CellFormat(contentW/2, 5, r.tr(r.chap), "", 0, "R", false, 0, "")
	draw(f, cRule)
	f.SetLineWidth(0.3)
	f.Line(marginL, 21, pageW-marginR, 21)
	f.SetXY(marginL, marginT)
}

func (r *renderer) footer(vendor, version string) {
	f := r.f
	draw(f, cRule)
	f.SetLineWidth(0.3)
	f.Line(marginL, pageH-20, pageW-marginR, pageH-20)

	f.SetFont("Helvetica", "", 8)
	txt(f, cMuted)
	f.SetXY(marginL, pageH-16)
	f.CellFormat(contentW/2, 5, r.tr(vendor+"   ·   v"+version), "", 0, "L", false, 0, "")

	f.SetFont("Helvetica", "B", 8)
	txt(f, cFaint)
	f.SetXY(marginL+contentW/2, pageH-16)
	f.CellFormat(contentW/2, 5, r.tr(fmt.Sprintf("Página %d de {nb}", f.PageNo())), "", 0, "R", false, 0, "")
}

// ============ portada ============

func (r *renderer) cover(version, vendor string, at time.Time) {
	f := r.f
	f.AddPage()

	fill(f, cBrand)
	f.Rect(0, 0, pageW, 7, "F")

	// El icono de la marca, centrado. Si el .ico no trajera un PNG embebido,
	// se dibuja la marca vectorial para que la portada nunca quede vacía.
	if len(r.brand) > 0 {
		f.Image("brand", (pageW-42)/2, 40, 42, 0, false, "", 0, "")
	} else {
		// Marca.
		fill(f, cBrand)
		f.RoundedRect((pageW-34)/2, 44, 34, 34, 8, "[]", "F")
		f.SetFont("Helvetica", "B", 24)
		txt(f, cWhite)
		f.SetXY((pageW-34)/2, 51)
		f.CellFormat(34, 20, r.tr("e"), "", 0, "C", false, 0, "")
	}

	f.SetFont("Helvetica", "B", 34)
	txt(f, cInk)
	f.SetXY(marginL, 96)
	f.CellFormat(contentW, 15, r.tr("ezparking"), "", 1, "C", false, 0, "")

	f.SetFont("Helvetica", "", 15)
	txt(f, cBrandD)
	f.SetXY(marginL, 112)
	f.CellFormat(contentW, 9, r.tr("Manual del administrador"), "", 1, "C", false, 0, "")

	fill(f, cBrand)
	f.Rect((pageW-34)/2, 126, 34, 1.4, "F")

	f.SetFont("Helvetica", "", 11)
	txt(f, cBody)
	f.SetXY(marginL, 136)
	f.MultiCell(contentW, 6, r.tr(
		"Instalación, primer arranque, operación del turno, tarifas, respaldos y soporte. "+
			"Todo lo que hace falta para administrar el establecimiento sin depender de nadie."), "", "C", false)

	r.coverMeta(version, vendor, at)

	f.SetFont("Helvetica", "I", 9.5)
	txt(f, cMuted)
	f.SetXY(marginL, 234)
	f.MultiCell(contentW, 5, r.tr(
		"Los datos del negocio quedan en el equipo donde se instala la aplicación. "+
			"No se envían a internet y no requieren conexión para funcionar."), "", "C", false)

	f.SetFont("Helvetica", "B", 10)
	txt(f, cFaint)
	f.SetXY(marginL, 262)
	f.CellFormat(contentW, 6, r.tr(fmt.Sprintf("%s  ·  %d", vendor, at.Year())), "", 0, "C", false, 0, "")

	fill(f, cBrand)
	f.Rect(0, pageH-7, pageW, 7, "F")
}

func (r *renderer) coverMeta(version, vendor string, at time.Time) {
	f := r.f
	y0 := 168.0
	boxH := 46.0
	fill(f, cTint)
	f.RoundedRect(marginL, y0, contentW, boxH, 3, "[]", "F")

	rows := [][2]string{
		{"Versión documentada", version},
		{"Proveedor", vendor},
		{"Generado", at.Format("02/01/2006  15:04")},
	}
	y := y0 + 9
	for _, row := range rows {
		f.SetFont("Helvetica", "", 9.5)
		txt(f, cMuted)
		f.SetXY(marginL+8, y)
		f.CellFormat(60, 6, r.tr(row[0]), "", 0, "L", false, 0, "")

		f.SetFont("Helvetica", "B", 10.5)
		txt(f, cInk)
		f.SetXY(marginL+70, y)
		f.CellFormat(contentW-78, 6, r.tr(row[1]), "", 1, "L", false, 0, "")
		y += 12.5
	}
}

// ============ índice ============

func (r *renderer) toc(chapters []Chapter, toc map[int]int) {
	f := r.f
	f.SetFont("Helvetica", "B", 24)
	txt(f, cInk)
	f.SetXY(marginL, marginT)
	f.CellFormat(contentW, 12, r.tr("Contenido"), "", 1, "L", false, 0, "")
	fill(f, cBrand)
	f.Rect(marginL, f.GetY()+1, 28, 1.4, "F")
	f.Ln(12)

	for i, ch := range chapters {
		y := f.GetY()

		f.SetFont("Helvetica", "B", 11.5)
		txt(f, cBrandD)
		f.SetXY(marginL, y)
		f.CellFormat(12, 9, r.tr(fmt.Sprintf("%02d", i+1)), "", 0, "L", false, 0, "")

		f.SetFont("Helvetica", "", 12)
		txt(f, cInk)
		f.SetXY(marginL+14, y)
		f.CellFormat(contentW-14-16, 9, r.tr(ch.Title), "", 0, "L", false, 0, "")

		num := ""
		if toc != nil {
			num = fmt.Sprintf("%d", toc[i])
		}
		f.SetFont("Helvetica", "B", 11.5)
		txt(f, cMuted)
		f.SetXY(marginL+contentW-14, y)
		f.CellFormat(14, 9, num, "", 1, "R", false, 0, "")

		draw(f, cRule)
		f.SetLineWidth(0.2)
		f.Line(marginL+14, f.GetY(), pageW-marginR, f.GetY())
		f.Ln(4)
	}
}

// ============ capítulos ============

func (r *renderer) chapter(n int, ch Chapter) {
	f := r.f
	y0 := marginT

	f.SetFont("Helvetica", "B", 10)
	txt(f, cBrandD)
	f.SetXY(marginL, y0)
	f.CellFormat(contentW, 6, r.tr(spaced(fmt.Sprintf("CAPÍTULO %d", n))), "", 1, "L", false, 0, "")

	f.SetFont("Helvetica", "B", 23)
	txt(f, cInk)
	f.SetXY(marginL, y0+9)
	f.MultiCell(contentW, 11, r.tr(ch.Title), "", "L", false)

	fill(f, cBrand)
	f.Rect(marginL, f.GetY()+2, 34, 1.4, "F")
	f.SetY(f.GetY() + 10)

	if ch.Intro != "" {
		f.SetFont("Helvetica", "I", 11.5)
		txt(f, cMuted)
		f.MultiCell(contentW, 6, r.tr(ch.Intro), "", "L", false)
		f.Ln(4)
	}

	for _, b := range ch.Blocks {
		r.block(b)
	}
}

// spaced simula el tracking que Helvetica no trae: separa las letras para que
// los antetítulos respiren.
func spaced(s string) string {
	var b strings.Builder
	for i, rn := range s {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(rn)
	}
	return b.String()
}

func (r *renderer) block(b Block) {
	switch b.Kind {
	case Sub:
		r.sub(b.Text)
	case Para:
		r.para(b.Text)
	case Steps, Bullet:
		r.list(b)
	case Note:
		r.note(b.Text)
	case Table:
		r.table(b)
	}
}

func (r *renderer) sub(text string) {
	f := r.f
	r.ensureRoom(18)
	f.Ln(3)
	y := f.GetY()
	fill(f, cBrand)
	f.Rect(marginL, y+1.4, 1.4, 5.6, "F")
	f.SetFont("Helvetica", "B", 13)
	txt(f, cInk)
	f.SetXY(marginL+5, y)
	f.MultiCell(contentW-5, 6.8, r.tr(text), "", "L", false)
	f.Ln(2)
}

func (r *renderer) para(text string) {
	f := r.f
	f.SetFont("Helvetica", "", 10.5)
	txt(f, cBody)
	f.MultiCell(contentW, lineH, r.tr(text), "", "L", false)
	f.Ln(3)
}

func (r *renderer) list(b Block) {
	f := r.f
	const indent = 10.0
	for i, item := range b.Items {
		marker := "•"
		if b.Kind == Steps {
			marker = fmt.Sprintf("%d.", i+1)
		}
		f.SetFont("Helvetica", "", 10.5)
		lines := f.SplitLines([]byte(r.tr(item)), contentW-indent)
		h := float64(len(lines))*lineH + 1.6
		r.ensureRoom(h)
		y := f.GetY()

		f.SetFont("Helvetica", "B", 10.5)
		txt(f, cBrandD)
		f.SetXY(marginL, y)
		f.CellFormat(indent, lineH, r.tr(marker), "", 0, "L", false, 0, "")

		f.SetFont("Helvetica", "", 10.5)
		txt(f, cBody)
		f.SetXY(marginL+indent, y)
		f.MultiCell(contentW-indent, lineH, r.tr(item), "", "L", false)
		f.Ln(1.6)
	}
	f.Ln(3)
}

// note: caja con círculo informativo. El alto se calcula con la misma fuente
// con la que se dibuja, para que la caja nunca quede partida ni desbordada.
func (r *renderer) note(text string) {
	f := r.f
	const padL = 16.0
	innerW := contentW - padL - 6
	f.SetFont("Helvetica", "", 9.8)
	lines := f.SplitLines([]byte(r.tr(text)), innerW)
	h := float64(len(lines))*4.9 + 10
	if h < 15 {
		h = 15
	}
	r.ensureRoom(h + 4)
	y := f.GetY()

	fill(f, cTint)
	f.RoundedRect(marginL, y, contentW, h, 2.5, "[]", "F")

	cx, cy := marginL+9, y+h/2
	fill(f, cBrand)
	f.Circle(cx, cy, 3.2, "F")
	f.SetFont("Helvetica", "B", 8)
	txt(f, cWhite)
	f.SetXY(cx-3.2, cy-2.1)
	f.CellFormat(6.4, 4.2, r.tr("i"), "", 0, "C", false, 0, "")

	f.SetFont("Helvetica", "", 9.8)
	txt(f, cBrandD)
	f.SetXY(marginL+padL, y+(h-float64(len(lines))*4.9)/2)
	f.MultiCell(innerW, 4.9, r.tr(text), "", "L", false)

	f.SetY(y + h + 4)
}

// table: cabecera de marca, filas alternadas y separadores horizontales. La
// primera columna se mide EN NEGRITA, que es como se dibuja: medirla en regular
// subestimaba las líneas y las filas se montaban unas sobre otras.
func (r *renderer) table(b Block) {
	f := r.f
	const pad = 3.5

	f.SetFont("Helvetica", "B", 9.8)
	colA := f.GetStringWidth(r.tr(b.Head[0])) + pad*2
	for _, row := range b.Rows {
		if w := f.GetStringWidth(r.tr(row[0])) + pad*2; w > colA {
			colA = w
		}
	}
	if colA < 30 {
		colA = 30
	}
	if colA > 80 {
		colA = 80
	}
	colB := contentW - colA

	r.tableHeader(b, colA, colB, pad)

	for i, row := range b.Rows {
		f.SetFont("Helvetica", "B", 9.8)
		left := f.SplitLines([]byte(r.tr(row[0])), colA-pad*2)
		f.SetFont("Helvetica", "", 9.8)
		right := f.SplitLines([]byte(r.tr(row[1])), colB-pad*2)
		n := len(left)
		if len(right) > n {
			n = len(right)
		}
		rh := float64(n)*4.8 + 5.5
		if rh < 10 {
			rh = 10
		}

		if f.GetY()+rh > pageH-marginB {
			f.AddPage()
			r.tableHeader(b, colA, colB, pad)
		}

		y := f.GetY()
		if i%2 == 1 {
			fill(f, cRowAlt)
			f.Rect(marginL, y, contentW, rh, "F")
		}

		f.SetFont("Helvetica", "B", 9.8)
		txt(f, cInk)
		f.SetXY(marginL+pad, y+2.7)
		f.MultiCell(colA-pad*2, 4.8, r.tr(row[0]), "", "L", false)

		f.SetFont("Helvetica", "", 9.8)
		txt(f, cBody)
		f.SetXY(marginL+colA, y+2.7)
		f.MultiCell(colB-pad, 4.8, r.tr(row[1]), "", "L", false)

		f.SetY(y + rh)
		draw(f, cRule)
		f.SetLineWidth(0.2)
		f.Line(marginL, f.GetY(), pageW-marginR, f.GetY())
	}
	f.Ln(6)
}

func (r *renderer) tableHeader(b Block, colA, colB, pad float64) {
	f := r.f
	r.ensureRoom(18)
	y := f.GetY()
	fill(f, cBrand)
	f.RoundedRect(marginL, y, contentW, 9.5, 2, "12", "F")
	f.Rect(marginL, y+4.7, contentW, 4.8, "F")

	f.SetFont("Helvetica", "B", 9.5)
	txt(f, cWhite)
	f.SetXY(marginL+pad, y+2.4)
	f.CellFormat(colA-pad, 5, r.tr(b.Head[0]), "", 0, "L", false, 0, "")
	f.SetXY(marginL+colA, y+2.4)
	f.CellFormat(colB-pad, 5, r.tr(b.Head[1]), "", 0, "L", false, 0, "")

	f.SetY(y + 9.5)
}

func (r *renderer) ensureRoom(needed float64) {
	if r.f.GetY()+needed > pageH-marginB {
		r.f.AddPage()
	}
}

// ============ icono de marca ============

// brandPNG extrae el payload PNG más grande del .ico de la marca. Los iconos
// modernos guardan PNG dentro del contenedor; si este no lo trajera, la
// portada cae al respaldo vectorial.
func brandPNG() []byte {
	png, ok := extractPNGFromICO(brandICO)
	if !ok {
		return nil
	}
	return png
}

func extractPNGFromICO(data []byte) ([]byte, bool) {
	if len(data) < 6 || data[0] != 0 || data[1] != 0 || data[2] != 1 || data[3] != 0 {
		return nil, false
	}
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	var best []byte
	bestArea := 0
	for i := 0; i < count; i++ {
		off := 6 + i*16
		if off+16 > len(data) {
			break
		}
		w := int(data[off])
		h := int(data[off+1])
		if w == 0 {
			w = 256
		}
		if h == 0 {
			h = 256
		}
		n := binary.LittleEndian.Uint32(data[off+8 : off+12])
		o := binary.LittleEndian.Uint32(data[off+12 : off+16])
		if uint64(o)+uint64(n) > uint64(len(data)) {
			continue
		}
		payload := data[o : o+n]
		if len(payload) < 8 || payload[0] != 0x89 || payload[1] != 'P' || payload[2] != 'N' || payload[3] != 'G' {
			continue
		}
		if w*h > bestArea {
			bestArea = w * h
			best = payload
		}
	}
	if best == nil {
		return nil, false
	}
	return best, true
}

// Plain devuelve el manual como texto plano, para leerlo sin visor de PDF o
// pegarlo en un correo. Comparte el contenido: no hay dos fuentes.
func Plain(version, vendor string, at time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ezparking %s · Manual del administrador\n", version)
	fmt.Fprintf(&b, "%s · %s\n\n", vendor, at.Format("02/01/2006 15:04"))
	for i, ch := range Content() {
		fmt.Fprintf(&b, "\n%d. %s\n%s\n", i+1, strings.ToUpper(ch.Title), strings.Repeat("=", 60))
		if ch.Intro != "" {
			fmt.Fprintf(&b, "%s\n", ch.Intro)
		}
		for _, bl := range ch.Blocks {
			switch bl.Kind {
			case Sub:
				fmt.Fprintf(&b, "\n-- %s --\n", bl.Text)
			case Para:
				fmt.Fprintf(&b, "\n%s\n", bl.Text)
			case Steps:
				for j, it := range bl.Items {
					fmt.Fprintf(&b, "  %d. %s\n", j+1, it)
				}
			case Bullet:
				for _, it := range bl.Items {
					fmt.Fprintf(&b, "  - %s\n", it)
				}
			case Note:
				fmt.Fprintf(&b, "\n  NOTA: %s\n", bl.Text)
			case Table:
				fmt.Fprintf(&b, "\n  %s | %s\n", bl.Head[0], bl.Head[1])
				for _, row := range bl.Rows {
					fmt.Fprintf(&b, "  %s: %s\n", row[0], row[1])
				}
			}
		}
	}
	return b.String()
}
