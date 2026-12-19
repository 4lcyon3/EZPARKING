// Package report define el balance financiero y el detalle de movimientos.
// Todos los importes viajan en unidades mínimas y con signo: los egresos y las
// anulaciones son negativos, de modo que sumar la columna da el neto real.
package report

import "time"

type Kind string

const (
	KindCharge   Kind = "COBRO"
	KindReversal Kind = "ANULACION"
	KindExpense  Kind = "EGRESO"
)

func (k Kind) Valid() bool {
	return k == "" || k == KindCharge || k == KindReversal || k == KindExpense
}

type Format string

const (
	FormatCSV  Format = "csv"
	FormatXLSX Format = "xlsx"
	FormatPDF  Format = "pdf"
)

func (f Format) Valid() bool { return f == FormatCSV || f == FormatXLSX || f == FormatPDF }

type Filter struct {
	From, To      time.Time
	Kind          Kind
	MethodID      int64
	CategoryID    int64
	Query         string
	IncludeVoided bool
	Limit, Offset int
}

type Balance struct {
	GrossMinor     int64
	ReversalsMinor int64 // magnitud positiva
	PenaltiesMinor int64 // informativa: ya está dentro del bruto
	ExpensesMinor  int64 // magnitud positiva
	ChargesCount   int
	ReversalsCount int
	ExpensesCount  int
	Currency       string
	Digits         int
	From, To       time.Time
}

func (b Balance) NetMinor() int64    { return b.GrossMinor - b.ReversalsMinor }
func (b Balance) ProfitMinor() int64 { return b.NetMinor() - b.ExpensesMinor }

type Movement struct {
	At          time.Time
	Kind        Kind
	Reference   string // ticket del vehículo o concepto del egreso
	Detail      string // placa · método, o categoría
	AmountMinor int64  // con signo
	Currency    string
	Operator    string
	Voided      bool
}

type Page struct {
	Items []Movement
	Total int
}

// Document es lo que se exporta. Un único documento alimenta los tres formatos.
type Document struct {
	Title   string
	Balance Balance
	Rows    []Movement
}
