package ticket

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrReasonRequired = errors.New("la reimpresión necesita un motivo de al menos 4 caracteres")
	ErrFormatInvalid  = errors.New("el formato de papel no es válido")
	ErrReasonTooLong  = errors.New("el motivo no puede superar los 200 caracteres")
)

const (
	MinReasonLen = 4
	MaxReasonLen = 200
)

type Format string

const (
	Format58 Format = "T58" // rollo térmico de 2 pulgadas
	Format80 Format = "T80" // rollo térmico de 3 pulgadas
	FormatA4 Format = "A4"  // impresora común
)

func ParseFormat(s string) (Format, bool) {
	switch Format(strings.ToUpper(strings.TrimSpace(s))) {
	case Format58:
		return Format58, true
	case Format80:
		return Format80, true
	case FormatA4:
		return FormatA4, true
	default:
		return "", false
	}
}

func (f Format) WidthMM() float64 {
	switch f {
	case Format58:
		return 58
	case Format80:
		return 80
	default:
		return 210
	}
}

func (f Format) Label() string {
	switch f {
	case Format58:
		return `58 mm (2")`
	case Format80:
		return `80 mm (3")`
	default:
		return "A4"
	}
}

func ValidateReason(number int, reason string) error {
	r := strings.TrimSpace(reason)
	if len(r) > MaxReasonLen {
		return ErrReasonTooLong
	}
	if number > 1 && len(r) < MinReasonLen {
		return ErrReasonRequired
	}
	return nil
}

type Print struct {
	ID        int64
	StayID    int64
	Number    int
	Format    Format
	Reason    string
	Operator  string
	PrintedAt time.Time
}

type Line struct {
	Name        string
	AmountMinor int64
}

type Payment struct {
	ID             int64
	TariffMinor    int64
	PenaltiesMinor int64
	TotalMinor     int64
	Method         string
	Reference      string
	Operator       string
	PaidAt         time.Time
	Lines          []Line
}

type Business struct {
	Name     string
	Document string
	Address  string
	Phone    string
}

type Document struct {
	StayID          int64
	Ticket          string
	Plate           string
	VehicleType     string
	IconKey         string
	Description     string
	EntryAt         time.Time
	CoverageUntil   time.Time
	HasCoverage     bool
	Quantity        int
	SchemeName      string
	SchemeVersion   int
	Occupancy       string
	Financial       string
	Incident        string
	ExitAt          *time.Time
	ExitMode        string
	Operator        string
	Currency        string
	Digits          int
	Timezone        string
	Location        *time.Location
	Business        Business
	DurationSeconds int64
	Payment         *Payment
	Prints          []Print
	PrintCount      int
	GeneratedAt     time.Time
}

func (d Document) Paid() bool { return d.Payment != nil }

func (d Document) NextNumber() int { return d.PrintCount + 1 }

func (d Document) ReasonRequired() bool { return d.PrintCount >= 1 }
func (d Document) Title() string {
	if d.Paid() {
		return "COMPROBANTE DE PAGO"
	}
	return "COMPROBANTE DE INGRESO"
}
