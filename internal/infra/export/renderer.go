// Package export convierte un documento de reporte en CSV, XLSX o PDF.
// Los tres formatos parten del mismo report.Document: no pueden discrepar.
package export

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/xuri/excelize/v2"

	"github.com/4lcyon3/ezparking/internal/domain"
	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/report"
)

type Renderer struct{}

var _ ports.ReportRenderer = Renderer{}

func (Renderer) Render(format report.Format, doc report.Document) ([]byte, error) {
	switch format {
	case report.FormatCSV:
		return renderCSV(doc)
	case report.FormatXLSX:
		return renderXLSX(doc)
	case report.FormatPDF:
		return renderPDF(doc)
	default:
		return nil, domain.ErrInvalidReportFormat
	}
}

func scale(digits int) float64 { return float64(int64(1) * pow10(digits)) }

func pow10(n int) int64 {
	v := int64(1)
	for i := 0; i < n; i++ {
		v *= 10
	}
	return v
}

func amountText(minor int64, digits int) string {
	neg := minor < 0
	if neg {
		minor = -minor
	}
	s := strconv.FormatInt(minor/pow10(digits), 10)
	if digits > 0 {
		frac := strconv.FormatInt(minor%pow10(digits), 10)
		for len(frac) < digits {
			frac = "0" + frac
		}
		s += "." + frac
	}
	if neg {
		s = "-" + s
	}
	return s
}

func kindLabel(k report.Kind) string {
	switch k {
	case report.KindCharge:
		return "Cobro"
	case report.KindReversal:
		return "Anulación"
	default:
		return "Egreso"
	}
}

func summaryRows(b report.Balance) [][2]string {
	d := b.Digits
	return [][2]string{
		{"Ingresos brutos", amountText(b.GrossMinor, d)},
		{"Anulaciones", "-" + amountText(b.ReversalsMinor, d)},
		{"Ingresos netos", amountText(b.NetMinor(), d)},
		{"Egresos", "-" + amountText(b.ExpensesMinor, d)},
		{"Utilidad", amountText(b.ProfitMinor(), d)},
		{"Penalidades (incluidas en ingresos)", amountText(b.PenaltiesMinor, d)},
	}
}

func header() []string {
	return []string{"Fecha", "Tipo", "Referencia", "Detalle", "Importe", "Divisa", "Operador", "Estado"}
}

func rowCells(m report.Movement, digits int) []string {
	state := "Activo"
	if m.Voided {
		state = "Anulado"
	}
	return []string{
		m.At.UTC().Format("2006-01-02 15:04:05"),
		kindLabel(m.Kind), m.Reference, m.Detail,
		amountText(m.AmountMinor, digits), m.Currency, m.Operator, state,
	}
}

func renderCSV(doc report.Document) ([]byte, error) {
	var buf bytes.Buffer
	// BOM: sin él, Excel en Windows interpreta el UTF-8 como ANSI y rompe los acentos.
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&buf)

	b := doc.Balance
	_ = w.Write([]string{doc.Title})
	_ = w.Write([]string{"Desde", b.From.UTC().Format(time.RFC3339), "Hasta", b.To.UTC().Format(time.RFC3339)})
	_ = w.Write([]string{})
	for _, r := range summaryRows(b) {
		_ = w.Write([]string{r[0], r[1], b.Currency})
	}
	_ = w.Write([]string{})
	_ = w.Write(header())
	for _, m := range doc.Rows {
		_ = w.Write(rowCells(m, b.Digits))
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func renderXLSX(doc report.Document) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	const sheet = "Reporte"
	f.SetSheetName("Sheet1", sheet)
	b := doc.Balance
	scaleF := scale(b.Digits)

	title, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 14}})
	bold, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	money, _ := f.NewStyle(&excelize.Style{CustomNumFmt: ptr("#,##0.00")})

	f.SetCellValue(sheet, "A1", doc.Title)
	f.SetCellStyle(sheet, "A1", "A1", title)
	f.SetCellValue(sheet, "A2", "Desde")
	f.SetCellValue(sheet, "B2", b.From.UTC().Format("2006-01-02 15:04"))
	f.SetCellValue(sheet, "C2", "Hasta")
	f.SetCellValue(sheet, "D2", b.To.UTC().Format("2006-01-02 15:04"))

	row := 4
	for _, s := range summaryRows(b) {
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), s[0])
		// Valor numérico real: la hoja debe poder sumar, no solo mostrar texto.
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), parseMinor(s[1])/scaleF)
		f.SetCellStyle(sheet, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), money)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), b.Currency)
		row++
	}

	row += 1
	head := row
	for i, h := range header() {
		cell, _ := excelize.CoordinatesToCellName(i+1, head)
		f.SetCellValue(sheet, cell, h)
	}
	end, _ := excelize.CoordinatesToCellName(len(header()), head)
	start, _ := excelize.CoordinatesToCellName(1, head)
	f.SetCellStyle(sheet, start, end, bold)

	for _, m := range doc.Rows {
		row++
		cells := rowCells(m, b.Digits)
		for i, v := range cells {
			cell, _ := excelize.CoordinatesToCellName(i+1, row)
			if i == 4 {
				f.SetCellValue(sheet, cell, float64(m.AmountMinor)/scaleF)
				f.SetCellStyle(sheet, cell, cell, money)
				continue
			}
			f.SetCellValue(sheet, cell, v)
		}
	}
	_ = f.SetColWidth(sheet, "A", "A", 22)
	_ = f.SetColWidth(sheet, "C", "D", 28)
	_ = f.SetColWidth(sheet, "E", "E", 14)

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func ptr(s string) *string { return &s }

func parseMinor(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func renderPDF(doc report.Document) ([]byte, error) {
	f := fpdf.New("P", "mm", "A4", "")
	f.SetMargins(12, 12, 14)
	f.SetAutoPageBreak(true, 16)
	tr := f.UnicodeTranslatorFromDescriptor("cp1252")
	b := doc.Balance

	widths := []float64{32, 20, 26, 42, 22, 14, 20, 16}
	drawHead := func() {
		f.SetFont("Helvetica", "B", 8)
		f.SetFillColor(226, 232, 240)
		for i, h := range header() {
			f.CellFormat(widths[i], 7, tr(h), "1", 0, "L", true, 0, "")
		}
		f.Ln(-1)
		f.SetFont("Helvetica", "", 8)
	}

	f.AddPage()
	f.SetFont("Helvetica", "B", 15)
	f.CellFormat(0, 9, tr(doc.Title), "", 1, "L", false, 0, "")
	f.SetFont("Helvetica", "", 9)
	f.CellFormat(0, 6, tr(fmt.Sprintf("Desde %s   Hasta %s   Divisa %s",
		b.From.Format("2006-01-02 15:04"), b.To.Format("2006-01-02 15:04"), b.Currency)), "", 1, "L", false, 0, "")
	f.Ln(2)

	f.SetFont("Helvetica", "B", 9)
	for _, s := range summaryRows(b) {
		f.CellFormat(90, 6, tr(s[0]), "0", 0, "L", false, 0, "")
		f.CellFormat(30, 6, tr(s[1]+" "+b.Currency), "0", 1, "R", false, 0, "")
	}
	f.Ln(3)
	drawHead()

	for _, m := range doc.Rows {
		if f.GetY() > 265 {
			f.AddPage()
			drawHead()
		}
		cells := rowCells(m, b.Digits)
		for i, v := range cells {
			align := "L"
			if i == 4 {
				align = "R"
			}
			f.CellFormat(widths[i], 6, tr(v), "1", 0, align, false, 0, "")
		}
		f.Ln(-1)
	}

	var buf bytes.Buffer
	if err := f.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
