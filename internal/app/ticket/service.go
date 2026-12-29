// Package ticket arma el comprobante del vehículo y registra cada impresión.
// El importe sale del cobro YA registrado: el papel nunca recalcula precios.
//
// El documento no se archiva. Se compone, se entrega a la impresora desde un
// área temporal y se borra. El asiento de impresión guarda número, formato,
// motivo y hora: con eso se regenera el mismo papel cuando haga falta.
package ticket

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
	"github.com/4lcyon3/ezparking/internal/domain/stay"
	"github.com/4lcyon3/ezparking/internal/domain/tariff"
	dticket "github.com/4lcyon3/ezparking/internal/domain/ticket"
)

type Prints interface {
	Count(ctx context.Context, stayID int64) (int, error)
	Insert(ctx context.Context, p *dticket.Print) error
	Get(ctx context.Context, printID int64) (dticket.Print, error)
	List(ctx context.Context, stayID int64) ([]dticket.Print, error)
}

type Renderer interface {
	Render(d dticket.Document, number int, reason string, f dticket.Format, at time.Time) ([]byte, error)
}

// TicketSpool entrega el documento sin conservarlo. Stage escribe en el área
// temporal del sistema y Discard programa su borrado.
type TicketSpool interface {
	Stage(name string, data []byte) (string, error)
	PrintTo(path, printer string) error
	Open(path string) error
	Discard(path string)
}

// PrinterList lee las impresoras del equipo. Se inyecta para que el caso de uso
// no dependa del sistema operativo ni de un comando concreto.
type PrinterList func() ([]dticket.Printer, error)

type Deps struct {
	Stays        ports.StayRepository
	Types        ports.VehicleTypeRepository
	Payments     ports.PaymentRepository
	Methods      ports.PaymentMethodRepository
	Installation ports.InstallationRepository
	Profile      ports.ProfileAdmin
	Prints       Prints
	Renderer     Renderer
	Spool        TicketSpool
	Printers     PrinterList
	Audit        ports.AuditWriter
	Tx           ports.Tx
	Clock        ports.Clock
}

type Service struct{ d Deps }

func New(d Deps) *Service { return &Service{d: d} }

func (s *Service) Detail(ctx context.Context, stayID int64) (dticket.Document, error) {
	st, err := s.d.Stays.GetByID(ctx, stayID)
	if err != nil {
		return dticket.Document{}, err
	}
	prof, err := s.d.Installation.Get(ctx)
	if err != nil {
		return dticket.Document{}, err
	}
	now := s.d.Clock.Now().UTC()

	typeName, iconKey := "", ""
	if vt, err := s.d.Types.Get(ctx, st.VehicleTypeID); err == nil && vt != nil {
		typeName, iconKey = vt.Name, vt.IconKey
	}

	doc := dticket.Document{
		StayID: st.ID, Ticket: st.TicketCode, Plate: string(st.Plate),
		VehicleType: typeName, IconKey: iconKey, Description: st.Description,
		EntryAt: st.EntryAt, CoverageUntil: st.CoverageUntil,
		Quantity:  st.QuantityContracted,
		Occupancy: string(st.Occupancy), Financial: string(st.Financial),
		Incident: string(stay.DeriveIncident(st, now)),
		ExitAt:   st.ExitAt, ExitMode: st.ExitMode, Operator: st.Operator,
		Currency: string(prof.Currency), Digits: prof.MinorDigits,
		Timezone: prof.Timezone, Location: prof.Location(), GeneratedAt: now,
	}
	doc.HasCoverage = st.CoverageUntil.After(st.EntryAt)

	end := now
	if st.ExitAt != nil {
		end = *st.ExitAt
	}
	doc.DurationSeconds = int64(end.Sub(st.EntryAt).Seconds())

	if snap, err := tariff.ParseSnapshot(st.TariffSnapshotJSON); err == nil {
		doc.SchemeName = snap.SchemeName
		doc.SchemeVersion = snap.Version
	}

	if b, err := s.d.Profile.Business(ctx); err == nil {
		doc.Business = dticket.Business{
			Name: b.Name, Document: b.Document, Address: b.Address, Phone: b.Phone,
		}
	}

	if ch, id, err := s.d.Payments.GetActiveCharge(ctx, st.ID); err == nil && ch != nil {
		p := &dticket.Payment{
			ID: id, TariffMinor: int64(ch.TariffMinor),
			TotalMinor: int64(ch.Total()), Method: s.methodName(ctx, ch.MethodID),
			Reference: ch.Reference, Operator: ch.Operator, PaidAt: ch.CutoffAt,
			Lines: make([]dticket.Line, 0, len(ch.Penalties)),
		}
		var pen int64
		for _, l := range ch.Penalties {
			pen += int64(l.AmountMinor)
			p.Lines = append(p.Lines, dticket.Line{Name: l.NameSnapshot, AmountMinor: int64(l.AmountMinor)})
		}
		p.PenaltiesMinor = pen
		doc.Payment = p
	}

	prints, err := s.d.Prints.List(ctx, st.ID)
	if err != nil {
		return dticket.Document{}, err
	}
	doc.Prints = prints
	doc.PrintCount = len(prints)
	return doc, nil
}

type PrintInput struct {
	StayID   int64
	Format   string
	Reason   string
	Printer  string
	Operator string
}

type PrintResult struct {
	PrintID    int64
	Filename   string
	Number     int
	PrintCount int
	Reason     string
	Format     string
	Printer    string
	// Sent indica que el trabajo se entregó a esa impresora concreta.
	Sent bool
	// Handoff indica que el documento se abrió con el visor del sistema.
	Handoff   bool
	SendError string
	Printers  []dticket.Printer
	Ticket    string
	Plate     string
}

// Print compone el documento, lo registra y lo entrega. El archivo temporal se
// borra solo: el asiento de impresión es lo que perdura.
func (s *Service) Print(ctx context.Context, in PrintInput) (PrintResult, error) {
	format, ok := dticket.ParseFormat(in.Format)
	if !ok {
		return PrintResult{}, dticket.ErrFormatInvalid
	}
	doc, err := s.Detail(ctx, in.StayID)
	if err != nil {
		return PrintResult{}, err
	}
	number := doc.NextNumber()
	reason := strings.TrimSpace(in.Reason)
	if err := dticket.ValidateReason(number, reason); err != nil {
		return PrintResult{}, err
	}
	if number == 1 {
		reason = ""
	}

	now := s.d.Clock.Now().UTC()
	operator := strings.TrimSpace(in.Operator)
	printers := s.printers()
	target := dticket.ResolvePrinter(printers, in.Printer)

	data, err := s.d.Renderer.Render(doc, number, reason, format, now)
	if err != nil {
		return PrintResult{}, fmt.Errorf("componer el ticket: %w", err)
	}
	name := documentName(doc.Ticket, number)
	path, err := s.d.Spool.Stage(name, data)
	if err != nil {
		return PrintResult{}, fmt.Errorf("preparar el ticket: %w", err)
	}

	rec := &dticket.Print{
		StayID: in.StayID, Format: format, Reason: reason,
		Operator: operator, PrintedAt: now,
	}
	err = s.d.Tx.Within(ctx, func(c context.Context) error {
		if err := s.d.Prints.Insert(c, rec); err != nil {
			return err
		}
		return s.d.Audit.Write(c, ports.AuditEntry{
			Timestamp: now, Operator: operator, Operation: "TICKET_IMPRIMIR",
			Entity: "stays", EntityID: in.StayID,
			AfterJSON: encode(map[string]any{
				"ticket": doc.Ticket, "placa": doc.Plate, "numero": rec.Number,
				"formato": string(format), "motivo": reason,
				"reimpresion":           number > 1,
				"impresoras_detectadas": len(printers),
				"impresora_destino":     target.Name,
				"destino_sin_conexion":  target.Offline,
			}),
			Description: fmt.Sprintf("Impresión Nº %d de %s", rec.Number, doc.Ticket),
		})
	})
	if err != nil {
		s.d.Spool.Discard(path)
		return PrintResult{}, err
	}

	res := PrintResult{
		PrintID: rec.ID, Filename: name, Number: rec.Number,
		PrintCount: number, Reason: reason, Format: string(format),
		Printer: target.Name, Printers: printers,
		Ticket: doc.Ticket, Plate: doc.Plate,
	}
	s.deliver(path, target, &res.Sent, &res.Handoff, &res.SendError)
	s.d.Spool.Discard(path)
	return res, nil
}

// OpenDocument vuelve a componer una impresión ya registrada y la abre. No
// consume un número nuevo ni crea otro asiento: es el mismo papel.
func (s *Service) OpenDocument(ctx context.Context, printID int64) error {
	path, rec, err := s.restage(ctx, printID)
	if err != nil {
		return err
	}
	defer s.d.Spool.Discard(path)
	if err := s.d.Spool.Open(path); err != nil {
		return fmt.Errorf("no se pudo abrir el documento: %w", err)
	}
	_ = rec
	return nil
}

// SendTo reenvía una impresión ya registrada a otra impresora. El correlativo
// del papel no se reutiliza ni se infla por cambiar de destino.
func (s *Service) SendTo(ctx context.Context, printID int64, printer, operator string) (dticket.Printer, error) {
	printers := s.printers()
	target := dticket.ResolvePrinter(printers, printer)
	if target.Name == "" {
		return dticket.Printer{}, errors.New("no hay ninguna impresora instalada en este equipo")
	}
	path, _, err := s.restage(ctx, printID)
	if err != nil {
		return target, err
	}
	defer s.d.Spool.Discard(path)

	if err := s.d.Spool.PrintTo(path, target.Name); err != nil {
		return target, err
	}
	now := s.d.Clock.Now().UTC()
	if s.d.Audit != nil {
		_ = s.d.Audit.Write(ctx, ports.AuditEntry{
			Timestamp: now, Operator: strings.TrimSpace(operator), Operation: "TICKET_REENVIAR",
			Entity: "ticket_prints", EntityID: printID,
			AfterJSON: encode(map[string]any{
				"impresora": target.Name, "sin_conexion": target.Offline,
			}),
			Description: "Ticket reenviado a " + target.Name,
		})
	}
	return target, nil
}

// restage recompone el documento EXACTO de una impresión: mismo número, mismo
// motivo, mismo formato y la misma hora de emisión que figura en el papel.
func (s *Service) restage(ctx context.Context, printID int64) (string, dticket.Print, error) {
	rec, err := s.d.Prints.Get(ctx, printID)
	if err != nil {
		return "", dticket.Print{}, err
	}
	doc, err := s.Detail(ctx, rec.StayID)
	if err != nil {
		return "", dticket.Print{}, err
	}
	data, err := s.d.Renderer.Render(doc, rec.Number, rec.Reason, rec.Format, rec.PrintedAt)
	if err != nil {
		return "", dticket.Print{}, fmt.Errorf("componer el ticket: %w", err)
	}
	path, err := s.d.Spool.Stage(documentName(doc.Ticket, rec.Number), data)
	if err != nil {
		return "", dticket.Print{}, fmt.Errorf("preparar el ticket: %w", err)
	}
	return path, rec, nil
}

func (s *Service) deliver(path string, target dticket.Printer, sent, handoff *bool, sendErr *string) {
	if target.Name != "" {
		if err := s.d.Spool.PrintTo(path, target.Name); err != nil {
			*sendErr = err.Error()
		} else {
			*sent = true
		}
	}
	// Si no se pudo entregar a la impresora, se abre el visor para que el
	// operador imprima desde ahí. Es el camino que siempre funciona.
	if !*sent {
		*handoff = s.d.Spool.Open(path) == nil
	}
}

func documentName(ticketCode string, number int) string {
	return fmt.Sprintf("ticket-%s-n%d.pdf", ticketCode, number)
}

func (s *Service) Printers(ctx context.Context) ([]dticket.Printer, error) {
	return s.printers(), nil
}

func (s *Service) printers() []dticket.Printer {
	if s.d.Printers == nil {
		return []dticket.Printer{}
	}
	list, err := s.d.Printers()
	if err != nil || list == nil {
		return []dticket.Printer{}
	}
	return list
}

func (s *Service) methodName(ctx context.Context, id int64) string {
	if id == 0 {
		return ""
	}
	list, err := s.d.Methods.List(ctx)
	if err != nil {
		return ""
	}
	for _, m := range list {
		if m.ID == id {
			return m.Name
		}
	}
	return ""
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
