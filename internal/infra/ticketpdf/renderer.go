// Package ticketpdf compone el comprobante con el tamaño EXACTO del papel:
// 58 mm o 80 mm para rollo térmico, A4 para impresora común.
//
// Regla de composición: ninguna palabra se parte por la mitad. Cada par
// etiqueta/valor se MIDE antes de repartirse; si no caben lado a lado, el valor
// baja a su propia línea a ancho completo. fpdf descuenta el margen interno de
// celda del ancho útil, así que se anula explícitamente: con él activo, la
// última letra de cada valor caía a la línea siguiente.
package ticketpdf

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"github.com/4lcyon3/ezparking/internal/domain/ticket"
)

type Renderer struct{}

type lineKind int

const (
	kindText lineKind = iota
	kindPair
	kindRule
	kindSpace
)

type line struct {
	kind  lineKind
	text  string
	left  string
	right string
	size  float64
	bold  bool
	align string
	pad   float64
}

type spec struct {
	width   float64
	margin  float64
	base    float64
	title   float64
	big     float64
	small   float64
	minimum float64
	leading float64
	dateFmt string
}

func specFor(f ticket.Format) spec {
	switch f {
	case ticket.Format58:
		return spec{
			width: 58, margin: 3.5, base: 7.4, title: 8.4, big: 10.5,
			small: 6.4, minimum: 5.6, leading: 1.30, dateFmt: "02/01/06 15:04",
		}
	case ticket.Format80:
		return spec{
			width: 80, margin: 4.5, base: 8.4, title: 9.6, big: 12.5,
			small: 7.2, minimum: 6.4, leading: 1.32, dateFmt: "02/01/2006 15:04",
		}
	default:
		return spec{
			width: 210, margin: 18, base: 11, title: 13, big: 20,
			small: 9.5, minimum: 8, leading: 1.36, dateFmt: "02/01/2006 15:04",
		}
	}
}

func (s spec) inner() float64 { return s.width - 2*s.margin }

func lineHeight(size, leading float64) float64 { return size * 0.3528 * leading }

func money(minor int64, currency string, digits int) string {
	div := 1.0
	for i := 0; i < digits; i++ {
		div *= 10
	}
	return fmt.Sprintf("%s %.*f", currency, digits, float64(minor)/div)
}

func duration(seconds int64) string {
	if seconds < 0 {
		seconds = 0
	}
	h := seconds / 3600
	m := (seconds % 3600) / 60
	if h > 0 {
		return fmt.Sprintf("%d h %d min", h, m)
	}
	return fmt.Sprintf("%d min", m)
}

// Render mide primero y imprime después con la MISMA lógica de composición, así
// la altura del rollo coincide con lo que realmente se dibuja.
func (Renderer) Render(d ticket.Document, number int, reason string, f ticket.Format, at time.Time) ([]byte, error) {
	s := specFor(f)
	lines := compose(d, number, reason, f, at, s)

	height := 297.0
	if f != ticket.FormatA4 {
		probe, err := newDoc(s.width, 500)
		if err != nil {
			return nil, err
		}
		used := draw(probe, lines, s)
		height = used + s.margin + 5
		if height < 70 {
			height = 70
		}
	}

	doc, err := newDoc(s.width, height)
	if err != nil {
		return nil, err
	}
	draw(doc, lines, s)

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func newDoc(width, height float64) (*fpdf.Fpdf, error) {
	f := fpdf.NewCustom(&fpdf.InitType{
		OrientationStr: "P",
		UnitStr:        "mm",
		Size:           fpdf.SizeType{Wd: width, Ht: height},
	})
	// Sin esto, cada celda pierde ~2 mm de ancho útil y los valores se parten.
	f.SetCellMargin(0)
	f.SetMargins(0, 0, 0)
	f.SetAutoPageBreak(false, 0)
	f.SetLineWidth(0.15)
	f.SetDrawColor(120, 120, 120)
	f.SetTextColor(15, 23, 42)
	f.AddPage()
	return f, nil
}

func compose(d ticket.Document, number int, reason string, f ticket.Format, at time.Time, s spec) []line {
	loc := d.Location
	if loc == nil {
		loc = time.UTC
	}
	stamp := func(t time.Time) string { return t.In(loc).Format(s.dateFmt) }

	L := make([]line, 0, 52)
	text := func(t string, size float64, bold bool, align string, pad float64) {
		if strings.TrimSpace(t) == "" {
			return
		}
		L = append(L, line{kind: kindText, text: t, size: size, bold: bold, align: align, pad: pad})
	}
	pair := func(l, r string, size float64, bold bool, pad float64) {
		if strings.TrimSpace(r) == "" {
			r = "—"
		}
		L = append(L, line{kind: kindPair, left: l, right: r, size: size, bold: bold, pad: pad})
	}
	rule := func(pad float64) { L = append(L, line{kind: kindRule, pad: pad}) }
	gap := func(h float64) { L = append(L, line{kind: kindSpace, pad: h}) }

	name := strings.TrimSpace(d.Business.Name)
	if name == "" {
		name = "ezparking"
	}
	text(strings.ToUpper(name), s.title, true, "C", 0)
	text(d.Business.Document, s.small, false, "C", 0.6)
	text(d.Business.Address, s.small, false, "C", 0.3)
	text(d.Business.Phone, s.small, false, "C", 0.3)

	rule(1.8)
	text(d.Title(), s.base, true, "C", 0)
	if number > 1 {
		text(fmt.Sprintf("REIMPRESIÓN Nº %d", number), s.base, true, "C", 0.8)
	}
	rule(1.8)

	pair("Ticket", d.Ticket, s.base, true, 0)
	plate := d.Plate
	if plate == "" {
		plate = "SIN PLACA"
	}
	pair("Placa", plate, s.big, true, 1.4)
	pair("Vehículo", d.VehicleType, s.base, false, 1.4)
	if d.Description != "" {
		text(d.Description, s.small, false, "L", 0.8)
	}

	rule(1.8)
	pair("Ingreso", stamp(d.EntryAt), s.base, false, 0)
	if d.ExitAt != nil {
		pair("Salida", stamp(*d.ExitAt), s.base, false, 0.7)
	}
	pair("Permanencia", duration(d.DurationSeconds), s.base, false, 0.7)
	if d.HasCoverage {
		pair("Cobertura", stamp(d.CoverageUntil), s.base, false, 0.7)
	}
	if d.Quantity > 1 {
		pair("Cantidad", fmt.Sprintf("%d", d.Quantity), s.base, false, 0.7)
	}

	// El nombre de la tarifa es texto libre: puede ser largo. Va a ancho
	// completo para que nunca se corte ni se parta por la mitad.
	if d.SchemeName != "" {
		gap(1.2)
		text("TARIFA", s.small, false, "L", 0)
		text(d.SchemeName, s.base, true, "L", 0.4)
		if d.SchemeVersion > 0 {
			text(fmt.Sprintf("Versión %d", d.SchemeVersion), s.small, false, "L", 0.3)
		}
	}

	rule(1.8)
	if p := d.Payment; p != nil {
		pair("Tarifa", money(p.TariffMinor, d.Currency, d.Digits), s.base, false, 0)
		for _, ln := range p.Lines {
			pair(ln.Name, money(ln.AmountMinor, d.Currency, d.Digits), s.small, false, 0.6)
		}
		rule(1.4)
		pair("TOTAL", money(p.TotalMinor, d.Currency, d.Digits), s.big, true, 0)
		rule(1.4)
		pair("Método", p.Method, s.base, false, 0.7)
		if p.Reference != "" {
			pair("Operación", p.Reference, s.base, false, 0.6)
		}
		pair("Cobrado", stamp(p.PaidAt), s.base, false, 0.6)
		pair("Recibo", fmt.Sprintf("#%d", p.ID), s.small, false, 0.6)
	} else {
		text("PENDIENTE DE PAGO", s.base, true, "C", 0)
		text("El importe se calcula al momento del cobro.", s.small, false, "C", 0.8)
	}

	if d.Incident == "FUERA_HORARIO" {
		text("* INGRESO FUERA DE HORARIO *", s.small, true, "C", 1.6)
	}
	if d.Incident == "FUGA" {
		text("* RETIRO POR FUGA *", s.small, true, "C", 1.6)
	}

	rule(1.8)
	if strings.TrimSpace(reason) != "" {
		text("MOTIVO DE REIMPRESIÓN", s.small, false, "L", 0)
		text(strings.TrimSpace(reason), s.small, false, "L", 0.4)
		gap(1)
	}
	pair("Impresión", fmt.Sprintf("Nº %d", number), s.small, false, 0)
	pair("Papel", f.Label(), s.small, false, 0.5)
	pair("Emitido", stamp(at), s.small, false, 0.5)
	if d.Operator != "" {
		pair("Operador", d.Operator, s.small, false, 0.5)
	}

	gap(2)
	text("Documento de gestión interna.", s.small, false, "C", 0)
	text("No es comprobante fiscal.", s.small, false, "C", 0.3)
	return L
}

func style(bold bool) string {
	if bold {
		return "B"
	}
	return ""
}

// fitSize baja el cuerpo hasta que la palabra más larga entre en el ancho.
// Preferimos letra pequeña a palabra partida: un ticket con "Biciclet a" es
// ilegible justo donde el operador necesita leer.
func fitSize(f *fpdf.Fpdf, tr func(string) string, text string, width, want, floor float64) float64 {
	size := want
	for size > floor {
		f.SetFont("Helvetica", "", size)
		worst := 0.0
		for _, w := range strings.Fields(tr(text)) {
			if v := f.GetStringWidth(w); v > worst {
				worst = v
			}
		}
		if worst <= width {
			return size
		}
		size -= 0.4
	}
	return floor
}

func draw(f *fpdf.Fpdf, lines []line, s spec) float64 {
	tr := f.UnicodeTranslatorFromDescriptor("cp1252")
	y := s.margin
	inner := s.inner()
	const gap = 2.0

	for _, ln := range lines {
		y += ln.pad
		switch ln.kind {
		case kindSpace:
			continue

		case kindRule:
			f.SetDrawColor(150, 150, 150)
			f.Line(s.margin, y+0.6, s.margin+inner, y+0.6)
			y += 2

		case kindText:
			size := fitSize(f, tr, ln.text, inner, ln.size, s.minimum)
			f.SetFont("Helvetica", style(ln.bold), size)
			f.SetTextColor(15, 23, 42)
			f.SetXY(s.margin, y)
			f.MultiCell(inner, lineHeight(size, s.leading), tr(ln.text), "", ln.align, false)
			y = f.GetY()

		case kindPair:
			l, r := tr(ln.left), tr(ln.right)
			f.SetFont("Helvetica", style(ln.bold), ln.size)
			lw := f.GetStringWidth(l)
			rw := f.GetStringWidth(r)

			if lw+rw+gap <= inner {
				// Lado a lado: la columna derecha se mide con holgura real.
				rightW := rw + 1.6
				leftW := inner - rightW
				lh := lineHeight(ln.size, s.leading)
				f.SetTextColor(74, 82, 96)
				f.SetXY(s.margin, y)
				f.MultiCell(leftW, lh, l, "", "L", false)
				end := f.GetY()
				f.SetTextColor(15, 23, 42)
				f.SetXY(s.margin+leftW, y)
				f.MultiCell(rightW, lh, r, "", "R", false)
				if f.GetY() > end {
					end = f.GetY()
				}
				y = end
				continue
			}

			// No caben: etiqueta arriba, valor a ancho completo debajo.
			f.SetFont("Helvetica", "", s.small)
			f.SetTextColor(74, 82, 96)
			f.SetXY(s.margin, y)
			f.MultiCell(inner, lineHeight(s.small, s.leading), l, "", "L", false)
			y = f.GetY()

			size := fitSize(f, tr, ln.right, inner, ln.size, s.minimum)
			f.SetFont("Helvetica", style(ln.bold), size)
			f.SetTextColor(15, 23, 42)
			f.SetXY(s.margin, y)
			f.MultiCell(inner, lineHeight(size, s.leading), r, "", "L", false)
			y = f.GetY() + 0.8
		}
	}
	return y
}
