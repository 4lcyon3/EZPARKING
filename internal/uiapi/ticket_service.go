package uiapi

import (
	"context"
	"time"

	appticket "github.com/4lcyon3/ezparking/internal/app/ticket"
	dticket "github.com/4lcyon3/ezparking/internal/domain/ticket"
)

type TicketService struct{ svc *appticket.Service }

func NewTicketService(s *appticket.Service) *TicketService { return &TicketService{svc: s} }

func init() {
	errorCodes[dticket.ErrReasonRequired] = "TICKET_REASON_REQUIRED"
	errorCodes[dticket.ErrReasonTooLong] = "TICKET_REASON_TOO_LONG"
	errorCodes[dticket.ErrFormatInvalid] = "TICKET_FORMAT_INVALID"
}

type TicketBusinessDTO struct {
	Name     string `json:"name"`
	Document string `json:"document"`
	Address  string `json:"address"`
	Phone    string `json:"phone"`
}

type TicketLineDTO struct {
	Name        string `json:"name"`
	AmountMinor int64  `json:"amountMinor"`
}

type TicketPaymentDTO struct {
	ID             int64           `json:"id"`
	TariffMinor    int64           `json:"tariffMinor"`
	PenaltiesMinor int64           `json:"penaltiesMinor"`
	TotalMinor     int64           `json:"totalMinor"`
	Method         string          `json:"method"`
	Reference      string          `json:"reference"`
	Operator       string          `json:"operator"`
	PaidAt         string          `json:"paidAt"`
	Lines          []TicketLineDTO `json:"lines"`
}

type TicketPrintDTO struct {
	Number    int    `json:"number"`
	Format    string `json:"format"`
	Reason    string `json:"reason"`
	Operator  string `json:"operator"`
	PrintedAt string `json:"printedAt"`
}

type PrinterDTO struct {
	Name    string `json:"name"`
	Default bool   `json:"default"`
	Shared  bool   `json:"shared"`
	Offline bool   `json:"offline"`
}

type TicketDetailDTO struct {
	StayID          int64             `json:"stayId"`
	Ticket          string            `json:"ticket"`
	Plate           string            `json:"plate"`
	VehicleType     string            `json:"vehicleType"`
	IconKey         string            `json:"iconKey"`
	Description     string            `json:"description"`
	EntryAt         string            `json:"entryAt"`
	CoverageUntil   string            `json:"coverageUntil"`
	HasCoverage     bool              `json:"hasCoverage"`
	Quantity        int               `json:"quantity"`
	SchemeName      string            `json:"schemeName"`
	SchemeVersion   int               `json:"schemeVersion"`
	Occupancy       string            `json:"occupancy"`
	Financial       string            `json:"financial"`
	Incident        string            `json:"incident"`
	ExitAt          string            `json:"exitAt,omitempty"`
	ExitMode        string            `json:"exitMode"`
	Operator        string            `json:"operator"`
	Currency        string            `json:"currency"`
	MinorDigits     int               `json:"minorDigits"`
	Timezone        string            `json:"timezone"`
	Business        TicketBusinessDTO `json:"business"`
	DurationSeconds int64             `json:"durationSeconds"`
	Paid            bool              `json:"paid"`
	Payment         *TicketPaymentDTO `json:"payment,omitempty"`
	Prints          []TicketPrintDTO  `json:"prints"`
	PrintCount      int               `json:"printCount"`
	NextNumber      int               `json:"nextNumber"`
	ReasonRequired  bool              `json:"reasonRequired"`
	GeneratedAt     string            `json:"generatedAt"`
}

type TicketPrintRequest struct {
	StayID   int64  `json:"stayId"`
	Format   string `json:"format"`
	Reason   string `json:"reason"`
	Printer  string `json:"printer"`
	Operator string `json:"operator"`
}

type TicketPrintResultDTO struct {
	PrintID    int64        `json:"printId"`
	Filename   string       `json:"filename"`
	Number     int          `json:"number"`
	PrintCount int          `json:"printCount"`
	Reason     string       `json:"reason"`
	Format     string       `json:"format"`
	Printer    string       `json:"printer"`
	Sent       bool         `json:"sent"`
	Handoff    bool         `json:"handoff"`
	SendError  string       `json:"sendError"`
	Printers   []PrinterDTO `json:"printers"`
	Ticket     string       `json:"ticket"`
	Plate      string       `json:"plate"`
}

type TicketSendRequest struct {
	PrintID  int64  `json:"printId"`
	Printer  string `json:"printer"`
	Operator string `json:"operator"`
}

type TicketSendResultDTO struct {
	Printer string `json:"printer"`
	Offline bool   `json:"offline"`
}

func ticketTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func toPrinterDTO(list []dticket.Printer) []PrinterDTO {
	out := make([]PrinterDTO, 0, len(list))
	for _, p := range list {
		out = append(out, PrinterDTO{Name: p.Name, Default: p.Default, Shared: p.Shared, Offline: p.Offline})
	}
	return out
}

func (s *TicketService) Detail(stayID int64) (TicketDetailDTO, error) {
	d, err := s.svc.Detail(context.Background(), stayID)
	if err != nil {
		return TicketDetailDTO{}, err
	}
	out := TicketDetailDTO{
		StayID: d.StayID, Ticket: d.Ticket, Plate: d.Plate,
		VehicleType: d.VehicleType, IconKey: d.IconKey, Description: d.Description,
		EntryAt: ticketTime(d.EntryAt), CoverageUntil: ticketTime(d.CoverageUntil),
		HasCoverage: d.HasCoverage, Quantity: d.Quantity,
		SchemeName: d.SchemeName, SchemeVersion: d.SchemeVersion,
		Occupancy: d.Occupancy, Financial: d.Financial, Incident: d.Incident,
		ExitMode: d.ExitMode, Operator: d.Operator,
		Currency: d.Currency, MinorDigits: d.Digits, Timezone: d.Timezone,
		Business: TicketBusinessDTO{
			Name: d.Business.Name, Document: d.Business.Document,
			Address: d.Business.Address, Phone: d.Business.Phone,
		},
		DurationSeconds: d.DurationSeconds, Paid: d.Paid(),
		Prints:     make([]TicketPrintDTO, 0, len(d.Prints)),
		PrintCount: d.PrintCount, NextNumber: d.NextNumber(),
		ReasonRequired: d.ReasonRequired(), GeneratedAt: ticketTime(d.GeneratedAt),
	}
	if d.ExitAt != nil {
		out.ExitAt = ticketTime(*d.ExitAt)
	}
	if p := d.Payment; p != nil {
		pd := &TicketPaymentDTO{
			ID: p.ID, TariffMinor: p.TariffMinor, PenaltiesMinor: p.PenaltiesMinor,
			TotalMinor: p.TotalMinor, Method: p.Method, Reference: p.Reference,
			Operator: p.Operator, PaidAt: ticketTime(p.PaidAt),
			Lines: make([]TicketLineDTO, 0, len(p.Lines)),
		}
		for _, l := range p.Lines {
			pd.Lines = append(pd.Lines, TicketLineDTO{Name: l.Name, AmountMinor: l.AmountMinor})
		}
		out.Payment = pd
	}
	for _, p := range d.Prints {
		out.Prints = append(out.Prints, TicketPrintDTO{
			Number: p.Number, Format: string(p.Format), Reason: p.Reason,
			Operator: p.Operator, PrintedAt: ticketTime(p.PrintedAt),
		})
	}
	return out, nil
}

func (s *TicketService) Print(r TicketPrintRequest) (TicketPrintResultDTO, error) {
	res, err := s.svc.Print(context.Background(), appticket.PrintInput{
		StayID: r.StayID, Format: r.Format, Reason: r.Reason, Printer: r.Printer,
		Operator: resolveOperator(r.Operator),
	})
	if err != nil {
		return TicketPrintResultDTO{}, err
	}
	return TicketPrintResultDTO{
		PrintID: res.PrintID, Filename: res.Filename,
		Number: res.Number, PrintCount: res.PrintCount, Reason: res.Reason,
		Format: res.Format, Printer: res.Printer, Sent: res.Sent,
		Handoff: res.Handoff, SendError: res.SendError,
		Printers: toPrinterDTO(res.Printers),
		Ticket:   res.Ticket, Plate: res.Plate,
	}, nil
}

func (s *TicketService) Printers() ([]PrinterDTO, error) {
	list, err := s.svc.Printers(context.Background())
	if err != nil {
		return nil, err
	}
	return toPrinterDTO(list), nil
}

// OpenDocument regenera el comprobante de una impresión ya registrada y lo
// abre. No consume un número nuevo: es el mismo papel.
func (s *TicketService) OpenDocument(printID int64) error {
	return s.svc.OpenDocument(context.Background(), printID)
}

func (s *TicketService) SendTo(r TicketSendRequest) (TicketSendResultDTO, error) {
	p, err := s.svc.SendTo(context.Background(), r.PrintID, r.Printer, resolveOperator(r.Operator))
	if err != nil {
		return TicketSendResultDTO{}, err
	}
	return TicketSendResultDTO{Printer: p.Name, Offline: p.Offline}, nil
}
